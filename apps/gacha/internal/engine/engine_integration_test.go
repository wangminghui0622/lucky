package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"lucky/apps/gacha/internal/store"
	"lucky/pkg/gamekit"
	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/tenantctx"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func testEngineDB(t *testing.T) (*gorm.DB, context.Context) {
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
	return db, tenantctx.WithTenant(context.Background(), 1)
}

func cleanupEnginePool(t *testing.T, db *gorm.DB, poolID int64) {
	t.Helper()
	_ = db.Exec("DELETE FROM gashapon_outbox_events WHERE tenant_id=1 AND aggregate_id IN (SELECT request_id FROM gashapon_orders WHERE tenant_id=1 AND pool_id=?)", poolID).Error
	for _, q := range []string{
		"DELETE FROM game_session_transitions WHERE tenant_id=1 AND mode='gashapon' AND request_id IN (SELECT request_id FROM gashapon_orders WHERE tenant_id=1 AND pool_id=?)",
		"DELETE FROM game_sessions WHERE tenant_id=1 AND mode='gashapon' AND request_id IN (SELECT request_id FROM gashapon_orders WHERE tenant_id=1 AND pool_id=?)",
		"DELETE FROM gashapon_awards WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM gashapon_records WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM gashapon_participations WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM gashapon_participants WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM gashapon_order_buckets WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM gashapon_buckets WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM gashapon_orders WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM gashapon_prizes WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM gashapon_prize_counters WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM gashapon_pools WHERE tenant_id=1 AND id=?",
	} {
		_ = db.Exec(q, poolID).Error
	}
}

func TestGashaponEngineLifecycle(t *testing.T) {
	db, ctx := testEngineDB(t)
	s := store.New(db)
	pool, err := s.CreatePool(ctx, store.CreatePoolInput{
		Name: fmt.Sprintf("engine-test-%d", time.Now().UnixNano()), TotalTickets: 5, PriceFen: 100, BucketCount: 1,
		Prizes: []store.PrizeInput{
			{PrizeIndex: 1, Name: "test prize", Grade: "N", Weight: 1, Quantity: 5, PrizeKind: 1, CashFen: 10},
		},
	})
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	if _, err := s.PublishPool(ctx, pool.ID); err != nil {
		t.Fatalf("publish pool: %v", err)
	}
	t.Cleanup(func() { cleanupEnginePool(t, db, pool.ID) })

	engine := NewGashaponEngine(db)
	requestID := fmt.Sprintf("engine-draw-%d", time.Now().UnixNano())
	options, _ := json.Marshal(map[string]any{
		"paymentMethod": 1,
		"engineSeed":    "3333333333333333333333333333333333333333333333333333333333333333",
	})
	sessionID, err := engine.Start(ctx, gamekit.StartInput{
		UserID: 1001, PoolID: pool.ID, RequestID: requestID, Count: 1, Options: options,
	})
	if err != nil {
		t.Fatalf("engine start: %v", err)
	}
	payload, _ := json.Marshal(map[string]any{"paymentId": "pay-engine"})
	result, err := engine.Handle(ctx, sessionID, gamekit.Command{Type: "draw", Payload: payload})
	if err != nil {
		t.Fatalf("engine handle: %v", err)
	}
	if result.State != 4 {
		t.Fatalf("expected DRAWN state, got %d", result.State)
	}
	snapshot, err := engine.Snapshot(ctx, sessionID)
	if err != nil || snapshot.Version != 2 {
		t.Fatalf("unexpected snapshot: %+v err=%v", snapshot, err)
	}
}
