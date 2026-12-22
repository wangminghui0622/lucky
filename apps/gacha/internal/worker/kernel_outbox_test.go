package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"lucky/apps/gacha/internal/store"
	"lucky/apps/gacha/internal/svc"
	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/kernel"
	"lucky/pkg/utils/tenantctx"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestProcessKernelOutboxEffect(t *testing.T) {
	dsn := os.Getenv("LUCKY_TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("LUCKY_TEST_MYSQL_DSN not set")
	}
	db, err := dbx.Open(dbx.Config{
		DataSource:             dsn,
		MaxOpenConns:           10,
		MaxIdleConns:           5,
		ConnMaxLifetimeSeconds: 300,
	})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	db.Logger = logger.Default.LogMode(logger.Silent)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	requestID := fmt.Sprintf("kernel-worker-none-%d", time.Now().UnixNano())
	eventKey := fmt.Sprintf("prize.grant:%s:1", requestID)
	t.Cleanup(func() {
		_ = db.Exec(`DELETE FROM kernel_effects WHERE tenant_id=1 AND aggregate_key=?`, eventKey).Error
		_ = db.Exec(`DELETE FROM kernel_aggregates WHERE tenant_id=1 AND aggregate_type='outbox.event' AND aggregate_key=?`, eventKey).Error
	})
	award := store.Award{
		RequestID: requestID, PoolID: 1, UserID: 1001, PrizeIndex: 99, Unit: 1,
		Name: "谢谢参与", PrizeKind: store.PrizeKindNone,
	}
	payload, err := json.Marshal(award)
	if err != nil {
		t.Fatalf("marshal award: %v", err)
	}
	var effectID int64
	if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return kernel.EnqueueOutboxTx(ctx, tx, 1, "gashapon", eventKey, requestID, "prize.grant", payload)
	}); err != nil {
		t.Fatalf("enqueue effect: %v", err)
	}
	if err := db.Raw(`SELECT id FROM kernel_effects WHERE tenant_id=1 AND aggregate_key=?`, eventKey).
		Scan(&effectID).Error; err != nil {
		t.Fatalf("load effect id: %v", err)
	}
	svcCtx := &svc.ServiceContext{DB: db, Store: store.New(db)}
	ops := kernelOps(svcCtx.Store, nil)
	if err := process(svcCtx, 1, &store.OutboxEvent{
		ID: effectID, EventType: "prize.grant", Payload: string(payload), Attempts: 0,
	}, ops); err != nil {
		t.Fatalf("process: %v", err)
	}
	var state uint8
	if err := db.Raw(`SELECT state FROM kernel_effects WHERE id=?`, effectID).Scan(&state).Error; err != nil {
		t.Fatalf("reload effect state: %v", err)
	}
	if state != kernel.EffectStateDone {
		t.Fatalf("expected effect done, got state=%d", state)
	}
}
