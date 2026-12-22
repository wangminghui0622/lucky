package gamekit

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/statekit"
	"lucky/pkg/utils/tenantctx"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func testKernelDB(t *testing.T) *gorm.DB {
	t.Helper()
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
	return db
}

func TestSessionKernelTransitionsAndRejectsInvalid(t *testing.T) {
	db := testKernelDB(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	mode := "kernel_test"
	requestID := fmt.Sprintf("game-kernel-test-%d", time.Now().UnixNano())
	aggregateType := SessionAggregateType(mode)
	t.Cleanup(func() {
		_ = db.Exec(`DELETE FROM kernel_aggregate_events WHERE tenant_id=? AND aggregate_type=? AND aggregate_key=?`,
			1, aggregateType, requestID).Error
		_ = db.Exec(`DELETE FROM kernel_aggregates WHERE tenant_id=? AND aggregate_type=? AND aggregate_key=?`,
			1, aggregateType, requestID).Error
	})

	machine := statekit.MustMachine("kernel_test.session", []statekit.Transition{
		{From: 0, To: 1},
		{From: 1, To: 2},
	})
	kernel := NewSessionKernel(NewSessionDecider(mode, machine, 0))
	blob := json.RawMessage(`{"step":1}`)
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := kernel.EnsureTx(ctx, tx, 1, mode, requestID, 0, json.RawMessage(`{"step":0}`)); err != nil {
			return err
		}
		return kernel.TransitionTx(ctx, tx, 1, mode, requestID, 0, 1, blob, "unit", "test")
	})
	if err != nil {
		t.Fatalf("transition: %v", err)
	}

	var row struct {
		State   int32
		Version int64
	}
	if err := db.Raw(`SELECT state, version FROM kernel_aggregates
		WHERE tenant_id=1 AND aggregate_type=? AND aggregate_key=?`, SessionAggregateType(mode), requestID).
		Scan(&row).Error; err != nil {
		t.Fatalf("load aggregate: %v", err)
	}
	if row.State != 1 || row.Version != 1 {
		t.Fatalf("unexpected aggregate state=%d version=%d", row.State, row.Version)
	}
	var events int64
	if err := db.Raw(`SELECT COUNT(*) FROM kernel_aggregate_events
		WHERE tenant_id=1 AND aggregate_type=? AND aggregate_key=? AND event_type=?`,
		SessionAggregateType(mode), requestID, SessionEventTransition).Scan(&events).Error; err != nil {
		t.Fatalf("count events: %v", err)
	}
	if events != 1 {
		t.Fatalf("expected 1 kernel event, got %d", events)
	}

	err = db.Transaction(func(tx *gorm.DB) error {
		return kernel.TransitionTx(ctx, tx, 1, mode, requestID, 1, 0, blob, "invalid", "test")
	})
	if err == nil {
		t.Fatalf("expected invalid transition error")
	}
	if err := db.Raw(`SELECT state, version FROM kernel_aggregates
		WHERE tenant_id=1 AND aggregate_type=? AND aggregate_key=?`, SessionAggregateType(mode), requestID).
		Scan(&row).Error; err != nil {
		t.Fatalf("reload aggregate: %v", err)
	}
	if row.State != 1 || row.Version != 1 {
		t.Fatalf("invalid transition changed aggregate state=%d version=%d", row.State, row.Version)
	}

	// SyncStateTx 用于投影修复：内核聚合已落后时前向推进，相同状态保持幂等。
	err = db.Transaction(func(tx *gorm.DB) error {
		if err := kernel.SyncStateTx(ctx, tx, 1, mode, requestID, 2, json.RawMessage(`{"step":2}`)); err != nil {
			return err
		}
		return kernel.SyncStateTx(ctx, tx, 1, mode, requestID, 2, json.RawMessage(`{"step":2}`))
	})
	if err != nil {
		t.Fatalf("sync state: %v", err)
	}
	if err := db.Raw(`SELECT state, version FROM kernel_aggregates
		WHERE tenant_id=1 AND aggregate_type=? AND aggregate_key=?`, SessionAggregateType(mode), requestID).
		Scan(&row).Error; err != nil {
		t.Fatalf("reload synced aggregate: %v", err)
	}
	if row.State != 2 || row.Version != 2 {
		t.Fatalf("unexpected synced aggregate state=%d version=%d", row.State, row.Version)
	}
}
