package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	infinitepb "lucky/apps/gacha/infinite"
	"lucky/apps/gacha/internal/infinite"
	"lucky/apps/gacha/internal/match"
	"lucky/apps/gacha/internal/store"
	matchpb "lucky/apps/gacha/match"
	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/gamekit"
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

func cleanupInfiniteEnginePool(t *testing.T, db *gorm.DB, poolID int64) {
	t.Helper()
	_ = db.Exec("DELETE FROM infinite_outbox_events WHERE tenant_id=1 AND aggregate_id IN (SELECT request_id FROM infinite_orders WHERE tenant_id=1 AND pool_id=?)", poolID).Error
	for _, q := range []string{
		"DELETE FROM game_session_transitions WHERE tenant_id=1 AND mode='infinite' AND request_id IN (SELECT request_id FROM infinite_orders WHERE tenant_id=1 AND pool_id=?)",
		"DELETE FROM game_sessions WHERE tenant_id=1 AND mode='infinite' AND request_id IN (SELECT request_id FROM infinite_orders WHERE tenant_id=1 AND pool_id=?)",
		"DELETE FROM infinite_awards WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM infinite_records WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM infinite_orders WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM infinite_prizes WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM infinite_prize_groups WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM infinite_pools WHERE tenant_id=1 AND id=?",
	} {
		_ = db.Exec(q, poolID).Error
	}
}

func TestInfiniteEngineLifecycle(t *testing.T) {
	db, ctx := testEngineDB(t)
	server := infinite.NewServer(db)
	pool, err := server.CreatePool(ctx, &infinitepb.CreatePoolRequest{
		Name: fmt.Sprintf("engine-infinite-%d", time.Now().UnixNano()), PriceFen: 100, ConfigJson: "{}",
		Prizes: []*infinitepb.Prize{
			{
				PrizeIndex: 1, Name: "test prize", Grade: "N", Weight: 1,
				StockMode: infinitepb.StockMode_STOCK_MODE_FINITE, Quantity: 3, Remaining: 3,
				PrizeKind: infinitepb.PrizeKind_PRIZE_KIND_POINTS, PointsAmount: 10,
			},
		},
	})
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	if _, err := server.PublishPool(ctx, &infinitepb.PoolKeyRequest{PoolId: pool.Pool.Id}); err != nil {
		t.Fatalf("publish pool: %v", err)
	}
	t.Cleanup(func() { cleanupInfiniteEnginePool(t, db, pool.Pool.Id) })

	engine := NewInfiniteEngine(db)
	options, _ := json.Marshal(map[string]any{
		"paymentMethod": 1,
		"engineSeed":    "4444444444444444444444444444444444444444444444444444444444444444",
	})
	sessionID, err := engine.Start(ctx, gamekit.StartInput{
		UserID: 1001, PoolID: pool.Pool.Id, RequestID: fmt.Sprintf("engine-infinite-draw-%d", time.Now().UnixNano()),
		Count: 1, Options: options,
	})
	if err != nil {
		t.Fatalf("engine start: %v", err)
	}
	snapshot, err := engine.Snapshot(ctx, sessionID)
	if err != nil || snapshot.State != 4 {
		t.Fatalf("unexpected infinite snapshot: %+v err=%v", snapshot, err)
	}
}

func cleanupMatchEnginePool(t *testing.T, db *gorm.DB, poolID int64) {
	t.Helper()
	_ = db.Exec(`DELETE FROM match_outbox_events WHERE tenant_id=1 AND (
		aggregate_id IN (SELECT request_id FROM match_sessions WHERE tenant_id=1 AND pool_id=?) OR
		aggregate_id IN (SELECT CAST(id AS CHAR) COLLATE utf8mb4_0900_ai_ci FROM match_sessions WHERE tenant_id=1 AND pool_id=?))`,
		poolID, poolID).Error
	for _, q := range []string{
		"DELETE FROM match_awards WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM match_settlements WHERE tenant_id=1 AND session_id IN (SELECT id FROM match_sessions WHERE tenant_id=1 AND pool_id=?)",
		"DELETE FROM match_rounds WHERE tenant_id=1 AND session_id IN (SELECT id FROM match_sessions WHERE tenant_id=1 AND pool_id=?)",
		"DELETE FROM match_records WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM game_session_transitions WHERE tenant_id=1 AND mode='match' AND request_id IN (SELECT request_id FROM match_sessions WHERE tenant_id=1 AND pool_id=?)",
		"DELETE FROM game_sessions WHERE tenant_id=1 AND mode='match' AND request_id IN (SELECT request_id FROM match_sessions WHERE tenant_id=1 AND pool_id=?)",
		"DELETE FROM match_sessions WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM match_prizes WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM match_pools WHERE tenant_id=1 AND id=?",
	} {
		_ = db.Exec(q, poolID).Error
	}
}

func TestMatchEngineLifecycle(t *testing.T) {
	db, ctx := testEngineDB(t)
	server := match.NewServer(db)
	pool, err := server.CreatePool(ctx, &matchpb.CreatePoolRequest{
		Name: fmt.Sprintf("engine-match-%d", time.Now().UnixNano()), PriceFen: 1000,
		RoundsPerPurchase: 1, MaxPairCount: 1, ConfigJson: `{"secondDestinyEnabled":false}`,
		Prizes: []*matchpb.Prize{
			{PrizeIndex: 1, TotalPairCount: 0, Quantity: 10, Remaining: 10, Name: "participant",
				Grade: "N", PrizeKind: matchpb.PrizeKind_PRIZE_KIND_CASH, CashFen: 10},
			{PrizeIndex: 2, TotalPairCount: 1, Quantity: 10, Remaining: 10, Name: "pair prize",
				Grade: "A", PrizeKind: matchpb.PrizeKind_PRIZE_KIND_CASH, CashFen: 100},
		},
	})
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	if _, err := server.PublishPool(ctx, &matchpb.PoolKeyRequest{PoolId: pool.Pool.Id}); err != nil {
		t.Fatalf("publish pool: %v", err)
	}
	t.Cleanup(func() { cleanupMatchEnginePool(t, db, pool.Pool.Id) })

	engine := NewMatchEngine(db)
	options, _ := json.Marshal(map[string]any{"paymentId": "pay-match"})
	sessionID, err := engine.Start(ctx, gamekit.StartInput{
		UserID: 1001, PoolID: pool.Pool.Id,
		RequestID: fmt.Sprintf("engine-match-start-%d", time.Now().UnixNano()), Options: options,
	})
	if err != nil {
		t.Fatalf("engine start: %v", err)
	}
	payload, _ := json.Marshal(map[string]any{"roundNo": 1, "patternId": 1})
	result, err := engine.Handle(ctx, sessionID, gamekit.Command{Type: "select_destiny", Payload: payload})
	if err != nil {
		t.Fatalf("engine handle: %v", err)
	}
	if result.State != match.MatchSessionPlaying {
		t.Fatalf("expected PLAYING state, got %d", result.State)
	}
}
