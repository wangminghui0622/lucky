package kernel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	// EffectTypeOutboxPublish 表示需要由 outbox dispatcher 投递到 Kafka 的可靠事件。
	EffectTypeOutboxPublish = "outbox.publish"
	// EffectTypeOutboxInfo 表示只落库审计、不投递 Kafka 的信息类事件。
	EffectTypeOutboxInfo = "outbox.info"
	// OutboxAggregateType 是信息类/发件箱事件的占位聚合类型；
	// 每个 event_key 对应一个唯一占位聚合，借用唯一键实现 outbox 幂等。
	OutboxAggregateType = "outbox.event"

	outboxEventKeyMaxLen = 128
)

// OutboxEffect 是写入 kernel_effects.payload 的发件箱载荷。
type OutboxEffect struct {
	Source      string          `json:"source,omitempty"`
	EventKey    string          `json:"eventKey"`
	AggregateID string          `json:"aggregateId"`
	EventType   string          `json:"eventType"`
	Payload     json.RawMessage `json:"payload"`
}

// EnqueueOutboxTx 在业务事务内把一条待投递 Kafka 的事件写入统一副作用表。
// 相同 tenant + event_key 幂等，行为等价于旧 outbox 表的唯一键去重。
func EnqueueOutboxTx(ctx context.Context, tx *gorm.DB, tenantID int64, source, eventKey, aggregateID, eventType string, payload json.RawMessage) error {
	return enqueueOutboxTx(ctx, tx, tenantID, source, eventKey, aggregateID, eventType, payload, EffectTypeOutboxPublish)
}

// EnqueueOutboxInfoTx 写入不需要投递 Kafka 的信息类事件。
func EnqueueOutboxInfoTx(ctx context.Context, tx *gorm.DB, tenantID int64, source, eventKey, aggregateID, eventType string, payload json.RawMessage) error {
	return enqueueOutboxTx(ctx, tx, tenantID, source, eventKey, aggregateID, eventType, payload, EffectTypeOutboxInfo)
}

func enqueueOutboxTx(ctx context.Context, tx *gorm.DB, tenantID int64, source, eventKey, aggregateID, eventType string,
	payload json.RawMessage, effectType string) error {
	if tx == nil {
		return errors.New("kernel outbox transaction is not configured")
	}
	if tenantID <= 0 || eventKey == "" || eventType == "" {
		return fmt.Errorf("%w: tenant, eventKey and eventType are required", ErrInvalidAggregate)
	}
	if len(eventKey) > outboxEventKeyMaxLen {
		return fmt.Errorf("%w: eventKey exceeds %d bytes", ErrInvalidAggregate, outboxEventKeyMaxLen)
	}
	if len(payload) == 0 {
		payload = json.RawMessage(`{}`)
	}
	if !json.Valid(payload) {
		return fmt.Errorf("%w: outbox payload is not valid JSON", ErrInvalidAggregate)
	}
	body, err := json.Marshal(OutboxEffect{
		Source: source, EventKey: eventKey, AggregateID: aggregateID,
		EventType: eventType, Payload: payload,
	})
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	// 每个 event_key 固定对应一个占位聚合；ON DUPLICATE 时通过 LAST_INSERT_ID(id)
	// 取回已有聚合 ID，避免额外 SELECT 和并发唯一键冲突。
	if err := tx.WithContext(ctx).Exec(`INSERT INTO kernel_aggregates
		(tenant_id, aggregate_type, aggregate_key, state, state_blob, version, last_error_code, created_at, updated_at)
		VALUES (?, ?, ?, 0, '{}', 0, '', ?, ?)
		ON DUPLICATE KEY UPDATE id=LAST_INSERT_ID(id)`,
		tenantID, OutboxAggregateType, eventKey, now, now).Error; err != nil {
		return err
	}
	var aggregateIDValue int64
	if err := tx.WithContext(ctx).Raw(`SELECT LAST_INSERT_ID()`).Scan(&aggregateIDValue).Error; err != nil {
		return err
	}
	if aggregateIDValue <= 0 {
		var record Aggregate
		if err := tx.WithContext(ctx).
			Where("tenant_id = ? AND aggregate_type = ? AND aggregate_key = ?", tenantID, OutboxAggregateType, eventKey).
			First(&record).Error; err != nil {
			return err
		}
		aggregateIDValue = record.ID
	}
	effectState := uint8(EffectStatePending)
	if effectType == EffectTypeOutboxInfo {
		effectState = EffectStateDone
	}
	return tx.WithContext(ctx).Exec(`INSERT INTO kernel_effects
		(tenant_id, aggregate_id, aggregate_type, aggregate_key, aggregate_version, effect_index,
		 effect_type, payload, state, attempts, available_at, locked_until, last_error, created_at, updated_at)
		VALUES (?, ?, ?, ?, 0, 0, ?, ?, ?, 0, ?, NULL, '', ?, ?)
		ON DUPLICATE KEY UPDATE id=id`,
		tenantID, aggregateIDValue, OutboxAggregateType, eventKey, effectType,
		string(body), effectState, now, now, now).Error
}

// ClaimOutboxEffects 领取一批到期的待投递 outbox 副作用。
// 领取只设置 processing 租约，不累加 attempts；attempts 保留给消费者业务重试计数。
func ClaimOutboxEffects(ctx context.Context, db *gorm.DB, limit int, lease time.Duration) ([]EffectRecord, error) {
	return ClaimOutboxEffectsAt(ctx, db, time.Now().UTC(), limit, lease)
}

// ClaimOutboxEffectsAt 使用指定时间领取，便于测试控制租约和退避时间。
func ClaimOutboxEffectsAt(ctx context.Context, db *gorm.DB, now time.Time, limit int, lease time.Duration) ([]EffectRecord, error) {
	if db == nil {
		return nil, errors.New("kernel outbox database is not configured")
	}
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	if lease <= 0 {
		lease = 5 * time.Minute
	}
	var rows []EffectRecord
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 进程崩溃或消费者长时间未确认时，回收处理中租约。
		if err := tx.Model(&EffectRecord{}).
			Where("effect_type = ? AND state = ? AND locked_until IS NOT NULL AND locked_until < ?",
				EffectTypeOutboxPublish, EffectStateProcessing, now).
			Updates(map[string]any{
				"state":        EffectStatePending,
				"available_at": now,
				"locked_until": nil,
				"last_error":   "outbox delivery lease expired",
				"updated_at":   now,
			}).Error; err != nil {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("effect_type = ? AND state = ? AND available_at <= ?",
				EffectTypeOutboxPublish, EffectStatePending, now).
			Order("id").
			Limit(limit).
			Find(&rows).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		ids := make([]int64, 0, len(rows))
		for i := range rows {
			ids = append(ids, rows[i].ID)
		}
		lockedUntil := now.Add(lease)
		if err := tx.Model(&EffectRecord{}).
			Where("id IN ? AND state = ?", ids, EffectStatePending).
			Updates(map[string]any{
				"state":        EffectStateProcessing,
				"locked_until": lockedUntil,
				"updated_at":   now,
			}).Error; err != nil {
			return err
		}
		for i := range rows {
			rows[i].State = EffectStateProcessing
			rows[i].LockedUntil = &lockedUntil
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// CompleteOutboxEffect 由消费者确认业务已处理完成。
func CompleteOutboxEffect(ctx context.Context, db *gorm.DB, tenantID, id int64) error {
	if db == nil {
		return errors.New("kernel outbox database is not configured")
	}
	return db.WithContext(ctx).Model(&EffectRecord{}).
		Where("tenant_id = ? AND id = ? AND effect_type = ? AND state IN ?",
			tenantID, id, EffectTypeOutboxPublish, []int32{int32(EffectStatePending), int32(EffectStateProcessing)}).
		Updates(map[string]any{
			"state":        EffectStateDone,
			"locked_until": nil,
			"last_error":   "",
			"updated_at":   time.Now().UTC(),
		}).Error
}

// RetryOutboxEffectConsume 由消费者记录业务失败并安排下一次投递。
// final 为 true 时标记最终失败，不再重新进入待投递队列。
func RetryOutboxEffectConsume(ctx context.Context, db *gorm.DB, tenantID, id int64, attempts int32, errMsg string, final bool) error {
	if db == nil {
		return errors.New("kernel outbox database is not configured")
	}
	now := time.Now().UTC()
	next := attempts + 1
	updates := map[string]any{
		"attempts":     gorm.Expr("attempts + 1"),
		"locked_until": nil,
		"last_error":   truncateEffectText(errMsg),
		"updated_at":   now,
	}
	if final {
		updates["state"] = EffectStateFailed
	} else {
		updates["state"] = EffectStatePending
		updates["available_at"] = now.Add(outboxEffectBackoff(next))
	}
	return db.WithContext(ctx).Model(&EffectRecord{}).
		Where("tenant_id = ? AND id = ? AND effect_type = ? AND state IN ?",
			tenantID, id, EffectTypeOutboxPublish, []int32{int32(EffectStatePending), int32(EffectStateProcessing)}).
		Updates(updates).Error
}

// RetryOutboxEffectPublish 记录投递 Kafka 失败并退避重试，不增加业务 attempts。
func RetryOutboxEffectPublish(ctx context.Context, db *gorm.DB, tenantID, id int64, delay time.Duration, errMsg string) error {
	if db == nil {
		return errors.New("kernel outbox database is not configured")
	}
	if delay <= 0 {
		delay = 5 * time.Second
	}
	now := time.Now().UTC()
	return db.WithContext(ctx).Model(&EffectRecord{}).
		Where("tenant_id = ? AND id = ? AND effect_type = ? AND state = ?",
			tenantID, id, EffectTypeOutboxPublish, EffectStateProcessing).
		Updates(map[string]any{
			"state":        EffectStatePending,
			"available_at": now.Add(delay),
			"locked_until": nil,
			"last_error":   truncateEffectText(errMsg),
			"updated_at":   now,
		}).Error
}

// FailOutboxEffect 把副作用标记为最终失败。
func FailOutboxEffect(ctx context.Context, db *gorm.DB, tenantID, id int64, reason string) error {
	if db == nil {
		return errors.New("kernel outbox database is not configured")
	}
	return db.WithContext(ctx).Model(&EffectRecord{}).
		Where("tenant_id = ? AND id = ? AND effect_type = ? AND state IN ?",
			tenantID, id, EffectTypeOutboxPublish, []int32{int32(EffectStatePending), int32(EffectStateProcessing)}).
		Updates(map[string]any{
			"state":        EffectStateFailed,
			"locked_until": nil,
			"last_error":   truncateEffectText(reason),
			"updated_at":   time.Now().UTC(),
		}).Error
}

// CleanupOutboxEffects 删除超过保留期的 outbox 副作用。
func CleanupOutboxEffects(ctx context.Context, db *gorm.DB, cutoff time.Time, batch, maxBatches int) (int64, error) {
	if db == nil {
		return 0, errors.New("kernel outbox database is not configured")
	}
	if batch <= 0 || batch > 5000 {
		batch = 1000
	}
	if maxBatches <= 0 {
		maxBatches = 50
	}
	var total int64
	// 已终态的投递事件按保留期清理；信息类事件无消费者，按保留期直接清理。
	for i := 0; i < maxBatches; i++ {
		res := db.WithContext(ctx).Exec(`DELETE FROM kernel_effects
			WHERE effect_type = ? AND state IN (?, ?) AND updated_at < ?
			LIMIT ?`, EffectTypeOutboxPublish, EffectStateDone, EffectStateFailed, cutoff, batch)
		if res.Error != nil {
			return total, res.Error
		}
		total += res.RowsAffected
		if res.RowsAffected < int64(batch) {
			break
		}
	}
	for i := 0; i < maxBatches; i++ {
		res := db.WithContext(ctx).Exec(`DELETE FROM kernel_effects
			WHERE effect_type = ? AND updated_at < ?
			LIMIT ?`, EffectTypeOutboxInfo, cutoff, batch)
		if res.Error != nil {
			return total, res.Error
		}
		total += res.RowsAffected
		if res.RowsAffected < int64(batch) {
			break
		}
	}
	return total, nil
}

func outboxEffectBackoff(attempts int32) time.Duration {
	if attempts <= 0 {
		return 0
	}
	delay := time.Duration(attempts*attempts) * time.Second
	if delay > time.Minute {
		return time.Minute
	}
	return delay
}

func truncateEffectText(value string) string {
	if len(value) <= 1000 {
		return value
	}
	return value[:1000]
}
