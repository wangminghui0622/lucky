package kernel

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"gorm.io/gorm"
)

func TestOutboxEffectEnqueueClaimAndAck(t *testing.T) {
	store := testKernelDB(t)
	db := store.db
	ctx := context.Background()
	tenant := int64(9100)
	eventKey := fmt.Sprintf("kernel.outbox.test:%d", time.Now().UnixNano())
	payload := json.RawMessage(`{"RequestID":"req-outbox","Unit":1}`)

	enqueue := func() {
		if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			return EnqueueOutboxTx(ctx, tx, tenant, "gashapon", eventKey, "req-outbox", "prize.grant", payload)
		}); err != nil {
			t.Fatalf("enqueue: %v", err)
		}
	}
	enqueue()
	enqueue() // 相同 eventKey 幂等

	var count int64
	if err := db.Model(&EffectRecord{}).
		Where("tenant_id = ? AND effect_type = ? AND aggregate_key = ?", tenant, EffectTypeOutboxPublish, eventKey).
		Count(&count).Error; err != nil {
		t.Fatalf("count effects: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 effect, got %d", count)
	}
	var record EffectRecord
	if err := db.Where("tenant_id = ? AND effect_type = ? AND aggregate_key = ?",
		tenant, EffectTypeOutboxPublish, eventKey).First(&record).Error; err != nil {
		t.Fatalf("load effect: %v", err)
	}
	if record.State != EffectStatePending || record.Attempts != 0 {
		t.Fatalf("unexpected effect initial state=%d attempts=%d", record.State, record.Attempts)
	}
	var data OutboxEffect
	if err := json.Unmarshal(record.Payload, &data); err != nil {
		t.Fatalf("decode outbox payload: %v", err)
	}
	if data.Source != "gashapon" || data.EventKey != eventKey || data.AggregateID != "req-outbox" ||
		data.EventType != "prize.grant" || string(data.Payload) != string(payload) {
		t.Fatalf("unexpected outbox effect payload: %+v", data)
	}

	now := time.Now().UTC().Add(time.Second)
	claimed, err := ClaimOutboxEffectsAt(ctx, db, now, 10, time.Minute)
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	if len(claimed) != 1 || claimed[0].ID != record.ID || claimed[0].State != EffectStateProcessing {
		t.Fatalf("unexpected claimed rows: %+v", claimed)
	}
	if claimed[0].Attempts != 0 {
		t.Fatalf("claim must not increment business attempts, got %d", claimed[0].Attempts)
	}

	// 模拟消费失败：重新进入待投递队列并增加业务 attempts。
	if err := RetryOutboxEffectConsume(ctx, db, tenant, record.ID, 0, "temporary failure", false); err != nil {
		t.Fatalf("retry consume: %v", err)
	}
	if err := db.Where("id = ?", record.ID).First(&record).Error; err != nil {
		t.Fatalf("reload effect: %v", err)
	}
	if record.State != EffectStatePending || record.Attempts != 1 || record.LastError != "temporary failure" {
		t.Fatalf("unexpected retried effect: %+v", record)
	}

	claimed, err = ClaimOutboxEffectsAt(ctx, db, time.Now().UTC().Add(5*time.Second), 10, time.Minute)
	if err != nil || len(claimed) != 1 {
		t.Fatalf("claim after retry: len=%d err=%v", len(claimed), err)
	}
	if claimed[0].Attempts != 1 {
		t.Fatalf("expected attempts=1 in envelope, got %d", claimed[0].Attempts)
	}
	if err := CompleteOutboxEffect(ctx, db, tenant, record.ID); err != nil {
		t.Fatalf("complete: %v", err)
	}
	if err := db.Where("id = ?", record.ID).First(&record).Error; err != nil {
		t.Fatalf("reload completed effect: %v", err)
	}
	if record.State != EffectStateDone || record.LastError != "" || record.LockedUntil != nil {
		t.Fatalf("unexpected completed effect: %+v", record)
	}

	// 信息类事件直接完成态，不进入 Kafka 投递队列。
	infoKey := eventKey + ":info"
	if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return EnqueueOutboxInfoTx(ctx, tx, tenant, "gashapon", infoKey, "req-outbox", "draw.completed", json.RawMessage(`{}`))
	}); err != nil {
		t.Fatalf("enqueue info: %v", err)
	}
	var info EffectRecord
	if err := db.Where("tenant_id = ? AND aggregate_key = ?", tenant, infoKey).First(&info).Error; err != nil {
		t.Fatalf("load info effect: %v", err)
	}
	if info.EffectType != EffectTypeOutboxInfo || info.State != EffectStateDone {
		t.Fatalf("unexpected info effect: %+v", info)
	}
	claimed, err = ClaimOutboxEffectsAt(ctx, db, time.Now().UTC().Add(time.Hour), 10, time.Minute)
	if err != nil {
		t.Fatalf("claim after info: %v", err)
	}
	if len(claimed) != 0 {
		t.Fatalf("info effect must not be claimed, got %d", len(claimed))
	}

	// 清理过期终态事件与过期信息事件。
	old := time.Now().UTC().Add(-48 * time.Hour)
	if err := db.Model(&EffectRecord{}).Where("id = ?", record.ID).Update("updated_at", old).Error; err != nil {
		t.Fatalf("age publish effect: %v", err)
	}
	if err := db.Model(&EffectRecord{}).Where("id = ?", info.ID).Update("updated_at", old).Error; err != nil {
		t.Fatalf("age info effect: %v", err)
	}
	cleaned, err := CleanupOutboxEffects(ctx, db, time.Now().UTC().Add(-24*time.Hour), 100, 10)
	if err != nil {
		t.Fatalf("cleanup effects: %v", err)
	}
	if cleaned < 2 {
		t.Fatalf("expected at least 2 cleaned effects, got %d", cleaned)
	}
	var remaining int64
	if err := db.Model(&EffectRecord{}).Where("id IN ?", []int64{record.ID, info.ID}).Count(&remaining).Error; err != nil {
		t.Fatalf("count remaining: %v", err)
	}
	if remaining != 0 {
		t.Fatalf("expected cleaned rows removed, got %d", remaining)
	}
}

func TestOutboxEffectPublishRetryAndFinalFailure(t *testing.T) {
	store := testKernelDB(t)
	db := store.db
	ctx := context.Background()
	tenant := int64(9100)
	eventKey := fmt.Sprintf("kernel.outbox.fail:%d", time.Now().UnixNano())
	if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return EnqueueOutboxTx(ctx, tx, tenant, "assets", eventKey, "req-fail", "wallet.hold", json.RawMessage(`{"amount":1}`))
	}); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	claimed, err := ClaimOutboxEffectsAt(ctx, db, time.Now().UTC().Add(time.Second), 10, time.Minute)
	if err != nil || len(claimed) != 1 {
		t.Fatalf("claim: len=%d err=%v", len(claimed), err)
	}
	if err := RetryOutboxEffectPublish(ctx, db, tenant, claimed[0].ID, 3*time.Second, "broker unavailable"); err != nil {
		t.Fatalf("retry publish: %v", err)
	}
	var record EffectRecord
	if err := db.Where("id = ?", claimed[0].ID).First(&record).Error; err != nil {
		t.Fatalf("reload effect: %v", err)
	}
	if record.State != EffectStatePending || record.Attempts != 0 || record.LastError != "broker unavailable" {
		t.Fatalf("unexpected publish retry effect: %+v", record)
	}
	// 未到 available_at 不应被领取。
	if rows, err := ClaimOutboxEffectsAt(ctx, db, time.Now().UTC(), 10, time.Minute); err != nil || len(rows) != 0 {
		t.Fatalf("early claim: len=%d err=%v", len(rows), err)
	}
	if rows, err := ClaimOutboxEffectsAt(ctx, db, time.Now().UTC().Add(10*time.Second), 10, time.Minute); err != nil || len(rows) != 1 {
		t.Fatalf("claim after delay: len=%d err=%v", len(rows), err)
	}
	if err := FailOutboxEffect(ctx, db, tenant, claimed[0].ID, "invalid payload"); err != nil {
		t.Fatalf("fail effect: %v", err)
	}
	if err := db.Where("id = ?", claimed[0].ID).First(&record).Error; err != nil {
		t.Fatalf("reload failed effect: %v", err)
	}
	if record.State != EffectStateFailed || record.LastError != "invalid payload" {
		t.Fatalf("unexpected failed effect: %+v", record)
	}
}
