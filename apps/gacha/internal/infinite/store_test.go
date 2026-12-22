package infinite

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/tenantctx"

	infinitepb "lucky/apps/gacha/infinite"

	"gorm.io/gorm/logger"
)

const testSeed = "2222222222222222222222222222222222222222222222222222222222222222"

func testServer(t *testing.T) *Server {
	t.Helper()
	dsn := os.Getenv("LUCKY_TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("LUCKY_TEST_MYSQL_DSN not set")
	}
	db, err := dbx.Open(dbx.Config{
		DataSource:             dsn,
		MaxOpenConns:           20,
		MaxIdleConns:           10,
		ConnMaxLifetimeSeconds: 300,
	})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	db.Logger = logger.Default.LogMode(logger.Silent)
	return NewServer(db)
}

func testCtx() context.Context {
	return tenantctx.WithTenant(context.Background(), 1)
}

func createInfinitePool(t *testing.T, s *Server, stock infinitepb.StockMode, quantity int32) int64 {
	t.Helper()
	resp, err := s.CreatePool(testCtx(), &infinitepb.CreatePoolRequest{
		Name:       fmt.Sprintf("infinite-test-%d", time.Now().UnixNano()),
		PriceFen:   100,
		ConfigJson: "{}",
		Prizes: []*infinitepb.Prize{{
			PrizeIndex: 1,
			Name:       "测试奖",
			Grade:      "A",
			Weight:     1,
			StockMode:  stock,
			Quantity:   quantity,
			Remaining:  quantity,
			PrizeKind:  infinitepb.PrizeKind_PRIZE_KIND_CASH,
			CashFen:    100,
		}},
	})
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	published, err := s.PublishPool(testCtx(), &infinitepb.PoolKeyRequest{PoolId: resp.Pool.Id})
	if err != nil {
		t.Fatalf("publish pool: %v", err)
	}
	t.Cleanup(func() { cleanupInfinite(t, s, published.Pool.Id) })
	return published.Pool.Id
}

func cleanupInfinite(t *testing.T, s *Server, poolID int64) {
	t.Helper()
	ctx := context.Background()
	_ = s.db.WithContext(ctx).Exec("DELETE FROM infinite_outbox_events WHERE tenant_id=1 AND aggregate_id IN (SELECT request_id FROM infinite_orders WHERE tenant_id=1 AND pool_id=?)", poolID).Error
	_ = s.db.WithContext(ctx).Exec(`DELETE ka FROM kernel_aggregates ka
		JOIN kernel_effects ke ON ke.tenant_id=ka.tenant_id AND ke.aggregate_id=ka.id
		WHERE ke.tenant_id=1 AND ke.effect_type IN ('outbox.publish', 'outbox.info')
		  AND JSON_UNQUOTE(JSON_EXTRACT(ke.payload, '$.aggregateId')) IN
		      (SELECT request_id FROM infinite_orders WHERE tenant_id=1 AND pool_id=?)`, poolID).Error
	_ = s.db.WithContext(ctx).Exec(`DELETE FROM kernel_effects
		WHERE tenant_id=1 AND effect_type IN ('outbox.publish', 'outbox.info')
		  AND JSON_UNQUOTE(JSON_EXTRACT(payload, '$.aggregateId')) IN
		      (SELECT request_id FROM infinite_orders WHERE tenant_id=1 AND pool_id=?)`, poolID).Error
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
		_ = s.db.WithContext(ctx).Exec(q, poolID).Error
	}
}

func TestInfiniteDrawIdempotent(t *testing.T) {
	s := testServer(t)
	poolID := createInfinitePool(t, s, infinitepb.StockMode_STOCK_MODE_FINITE, 5)
	req := fmt.Sprintf("infinite-idempotent-%d", time.Now().UnixNano())

	resp, err := s.Draw(testCtx(), &infinitepb.DrawRequest{
		RequestId: req, PoolId: poolID, UserId: 1, Count: 3,
		PaymentMethod: infinitepb.PaymentMethod_PAYMENT_METHOD_WALLET, EngineSeed: testSeed, PaymentId: "pay",
	})
	if err != nil {
		t.Fatalf("draw: %v", err)
	}
	if len(resp.Order.Awards) != 3 {
		t.Fatalf("expected 3 awards, got %d", len(resp.Order.Awards))
	}
	again, err := s.Draw(testCtx(), &infinitepb.DrawRequest{
		RequestId: req, PoolId: poolID, UserId: 1, Count: 3,
		PaymentMethod: infinitepb.PaymentMethod_PAYMENT_METHOD_WALLET, EngineSeed: testSeed,
	})
	if err != nil {
		t.Fatalf("draw idempotent: %v", err)
	}
	if len(again.Order.Awards) != 3 {
		t.Fatalf("idempotent awards changed: %d", len(again.Order.Awards))
	}
	var awards int64
	if err := s.db.Raw("SELECT COUNT(*) FROM infinite_awards WHERE tenant_id=1 AND request_id=?", req).Scan(&awards).Error; err != nil {
		t.Fatal(err)
	}
	if awards != 3 {
		t.Fatalf("expected 3 rows, got %d", awards)
	}
	var projection struct {
		State   int32
		Version int64
	}
	if err := s.db.Raw(`SELECT state, version FROM gacha_play.game_sessions
		WHERE tenant_id=1 AND mode='infinite' AND request_id=?`, req).Scan(&projection).Error; err != nil {
		t.Fatalf("load infinite session projection: %v", err)
	}
	if projection.State != orderDrawn || projection.Version != 2 {
		t.Fatalf("unexpected infinite session projection: %+v", projection)
	}
	var transitions int64
	if err := s.db.Raw(`SELECT COUNT(*) FROM gacha_play.game_session_transitions
		WHERE tenant_id=1 AND mode='infinite' AND request_id=?`, req).Scan(&transitions).Error; err != nil {
		t.Fatalf("count infinite transitions: %v", err)
	}
	if transitions != 1 {
		t.Fatalf("expected 1 infinite transition, got %d", transitions)
	}
}

func TestInfiniteFiniteStock(t *testing.T) {
	s := testServer(t)
	poolID := createInfinitePool(t, s, infinitepb.StockMode_STOCK_MODE_FINITE, 2)
	req := fmt.Sprintf("infinite-finite-%d", time.Now().UnixNano())
	resp, err := s.Draw(testCtx(), &infinitepb.DrawRequest{
		RequestId: req, PoolId: poolID, UserId: 2, Count: 2,
		PaymentMethod: infinitepb.PaymentMethod_PAYMENT_METHOD_WALLET, EngineSeed: testSeed,
	})
	if err != nil {
		t.Fatalf("draw: %v", err)
	}
	if len(resp.Order.Awards) != 2 {
		t.Fatalf("expected 2 awards, got %d", len(resp.Order.Awards))
	}
	var remaining int32
	if err := s.db.Raw("SELECT remaining FROM infinite_prizes WHERE tenant_id=1 AND pool_id=? ORDER BY prize_index LIMIT 1", poolID).Scan(&remaining).Error; err != nil {
		t.Fatal(err)
	}
	if remaining != 0 {
		t.Fatalf("expected remaining=0, got %d", remaining)
	}
	_, err = s.Draw(testCtx(), &infinitepb.DrawRequest{
		RequestId: fmt.Sprintf("infinite-empty-%d", time.Now().UnixNano()),
		PoolId:    poolID, UserId: 2, Count: 1,
		PaymentMethod: infinitepb.PaymentMethod_PAYMENT_METHOD_WALLET, EngineSeed: testSeed,
	})
	if err == nil {
		t.Fatal("expected prize exhausted")
	}
}

func TestInfiniteBoxAwardCreatesWarehouseItem(t *testing.T) {
	s := testServer(t)
	ctx := testCtx()
	templateID := int64(9902)
	_ = s.db.Exec("DELETE FROM box_drop_items WHERE tenant_id=1 AND template_id=?", templateID).Error
	_ = s.db.Exec("DELETE FROM box_templates WHERE tenant_id=1 AND id=?", templateID).Error
	if err := s.db.Exec(`INSERT INTO box_templates (id, tenant_id, name, status, expires_days, created_at, updated_at)
		VALUES (?, 1, 'infinite box', 1, 7, NOW(), NOW())`, templateID).Error; err != nil {
		t.Fatal(err)
	}
	if err := s.db.Exec(`INSERT INTO box_drop_items
		(tenant_id, template_id, item_no, sku_id, name, weight, quantity, remaining, created_at, updated_at)
		VALUES (1, ?, 1, 8001, 'BOX DROP', 1, -1, -1, NOW(), NOW())`, templateID).Error; err != nil {
		t.Fatal(err)
	}
	pool, err := s.CreatePool(ctx, &infinitepb.CreatePoolRequest{
		Name:       fmt.Sprintf("infinite-box-%d", time.Now().UnixNano()),
		PriceFen:   100,
		ConfigJson: "{}",
		Prizes: []*infinitepb.Prize{{
			PrizeIndex: 1, Name: "BOX PRIZE", Grade: "SP", Weight: 1,
			StockMode: infinitepb.StockMode_STOCK_MODE_FINITE, Quantity: 1, Remaining: 1, PrizeKind: infinitepb.PrizeKind(5), BoxTemplateId: templateID,
		}},
	})
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	if _, err := s.PublishPool(ctx, &infinitepb.PoolKeyRequest{PoolId: pool.Pool.Id}); err != nil {
		t.Fatalf("publish pool: %v", err)
	}
	req := fmt.Sprintf("infinite-box-%d", time.Now().UnixNano())
	t.Cleanup(func() {
		_ = s.db.Exec("DELETE FROM user_warehouse_items WHERE tenant_id=1 AND source_request_id=?", req).Error
		_ = s.db.Exec("DELETE FROM box_drop_items WHERE tenant_id=1 AND template_id=?", templateID).Error
		_ = s.db.Exec("DELETE FROM box_templates WHERE tenant_id=1 AND id=?", templateID).Error
		cleanupInfinite(t, s, pool.Pool.Id)
	})
	resp, err := s.Draw(ctx, &infinitepb.DrawRequest{
		RequestId: req, PoolId: pool.Pool.Id, UserId: 5001, Count: 1,
		PaymentMethod: infinitepb.PaymentMethod_PAYMENT_METHOD_WALLET, EngineSeed: testSeed,
	})
	if err != nil {
		t.Fatalf("draw: %v", err)
	}
	if len(resp.Order.Awards) != 1 || resp.Order.Awards[0].BoxTemplateId != templateID {
		t.Fatalf("unexpected award: %+v", resp.Order.Awards)
	}
	var item struct {
		ID            int64
		ItemType      int32
		BoxTemplateID int64
		Status        int32
	}
	res := s.db.Raw(`SELECT id, item_type, box_template_id, status FROM user_warehouse_items
		WHERE tenant_id=1 AND source_type='infinite' AND source_request_id=?`, req).Scan(&item)
	if res.Error != nil || res.RowsAffected == 0 {
		t.Fatalf("warehouse item missing: %v", res.Error)
	}
	if item.ItemType != 2 || item.BoxTemplateID != templateID || item.Status != 1 {
		t.Fatalf("unexpected warehouse item: %+v", item)
	}
}

func TestInfiniteProbabilityStrategy(t *testing.T) {
	s := testServer(t)
	ctx := testCtx()
	create := func(config string) int64 {
		t.Helper()
		resp, err := s.CreatePool(ctx, &infinitepb.CreatePoolRequest{
			Name:       fmt.Sprintf("infinite-prob-%d", time.Now().UnixNano()),
			PriceFen:   100,
			ConfigJson: config,
			Prizes: []*infinitepb.Prize{
				{PrizeIndex: 1, Name: "A", Grade: "A", Weight: 1, StockMode: infinitepb.StockMode_STOCK_MODE_FINITE, Quantity: 3, Remaining: 3, PrizeKind: infinitepb.PrizeKind_PRIZE_KIND_POINTS, PointsAmount: 10},
				{PrizeIndex: 2, Name: "B", Grade: "B", Weight: 1, StockMode: infinitepb.StockMode_STOCK_MODE_FINITE, Quantity: 1, Remaining: 1, PrizeKind: infinitepb.PrizeKind_PRIZE_KIND_POINTS, PointsAmount: 5},
			},
		})
		if err != nil {
			t.Fatalf("create pool: %v", err)
		}
		t.Cleanup(func() { cleanupInfinite(t, s, resp.Pool.Id) })
		return resp.Pool.Id
	}

	defaultPool := create("{}")
	detail, err := s.GetPool(ctx, &infinitepb.GetPoolRequest{PoolId: defaultPool})
	if err != nil {
		t.Fatalf("get default pool: %v", err)
	}
	if detail.Pool.Prizes[0].Probability != "75.00%" || detail.Pool.Prizes[1].Probability != "25.00%" {
		t.Fatalf("default strategy should be remaining quantity: %+v", detail.Pool.Prizes)
	}

	fixedPool := create(`{"probabilityStrategy":"FIXED_WEIGHT"}`)
	detail, err = s.GetPool(ctx, &infinitepb.GetPoolRequest{PoolId: fixedPool})
	if err != nil {
		t.Fatalf("get fixed pool: %v", err)
	}
	if detail.Pool.Prizes[0].Probability != "50.00%" || detail.Pool.Prizes[1].Probability != "50.00%" {
		t.Fatalf("fixed strategy should use weight: %+v", detail.Pool.Prizes)
	}
}

func TestInfinitePrizeGroups(t *testing.T) {
	s := testServer(t)
	ctx := testCtx()
	pool, err := s.CreatePool(ctx, &infinitepb.CreatePoolRequest{
		Name:       fmt.Sprintf("infinite-group-%d", time.Now().UnixNano()),
		PriceFen:   100,
		ConfigJson: "{}",
		Groups: []*infinitepb.PrizeGroup{
			{GroupCode: "A", Name: "A档", Weight: 1, SortOrder: 1},
			{GroupCode: "B", Name: "B档", Weight: 0, SortOrder: 2},
		},
		Prizes: []*infinitepb.Prize{
			{PrizeIndex: 1, Name: "A PRIZE", Grade: "A", Weight: 1, StockMode: infinitepb.StockMode_STOCK_MODE_FINITE,
				Quantity: 1, Remaining: 1, PrizeKind: infinitepb.PrizeKind_PRIZE_KIND_POINTS,
				PointsAmount: 100, GroupCode: "A"},
			{PrizeIndex: 2, Name: "B PRIZE", Grade: "B", Weight: 1, StockMode: infinitepb.StockMode_STOCK_MODE_FINITE,
				Quantity: 1, Remaining: 1, PrizeKind: infinitepb.PrizeKind_PRIZE_KIND_POINTS,
				PointsAmount: 50, GroupCode: "B"},
		},
	})
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	if _, err := s.PublishPool(ctx, &infinitepb.PoolKeyRequest{PoolId: pool.Pool.Id}); err != nil {
		t.Fatalf("publish: %v", err)
	}
	t.Cleanup(func() { cleanupInfinite(t, s, pool.Pool.Id) })

	resp, err := s.Draw(ctx, &infinitepb.DrawRequest{
		RequestId: fmt.Sprintf("group-draw-%d", time.Now().UnixNano()),
		PoolId:    pool.Pool.Id, UserId: 6001, Count: 1,
		PaymentMethod: infinitepb.PaymentMethod_PAYMENT_METHOD_WALLET, EngineSeed: testSeed,
	})
	if err != nil {
		t.Fatalf("draw: %v", err)
	}
	if len(resp.Order.Awards) != 1 {
		t.Fatalf("unexpected grouped award: %+v", resp.Order.Awards)
	}
	drawn := resp.Order.Awards[0].Name
	if drawn != "A PRIZE" && drawn != "B PRIZE" {
		t.Fatalf("unexpected grouped award: %+v", resp.Order.Awards)
	}

	detail, err := s.GetPool(ctx, &infinitepb.GetPoolRequest{PoolId: pool.Pool.Id})
	if err != nil {
		t.Fatalf("get pool: %v", err)
	}
	// 默认按剩余数量：抽走一个奖品后，该奖品所在组的概率变为 0，另一组为 100%。
	wantAProb, wantBProb := "100.00%", "0.00%"
	if drawn == "A PRIZE" {
		wantAProb, wantBProb = "0.00%", "100.00%"
	}
	if len(detail.Pool.Groups) != 2 || detail.Pool.Groups[0].Probability != wantAProb || detail.Pool.Groups[1].Probability != wantBProb {
		t.Fatalf("unexpected groups: %+v", detail.Pool.Groups)
	}
	if len(detail.Pool.Prizes) != 2 || detail.Pool.Prizes[0].GroupCode != "A" || detail.Pool.Prizes[0].Probability != wantAProb ||
		detail.Pool.Prizes[1].GroupCode != "B" || detail.Pool.Prizes[1].Probability != wantBProb {
		t.Fatalf("unexpected grouped prizes: %+v", detail.Pool.Prizes)
	}
	stats, err := s.GetPoolStats(ctx, &infinitepb.PoolStatsRequest{PoolId: pool.Pool.Id})
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if stats.Stats.TotalDraws != 1 || len(stats.Stats.Groups) != 2 {
		t.Fatalf("unexpected stats: %+v", stats.Stats)
	}
	wantA, wantB := int64(0), int64(1)
	if drawn == "B PRIZE" {
		wantA, wantB = 1, 0
	}
	if stats.Stats.Groups[0].DrawsSinceLastHit != wantA || stats.Stats.Groups[1].DrawsSinceLastHit != wantB {
		t.Fatalf("unexpected group hit stats: %+v", stats.Stats.Groups)
	}
}

func TestInfiniteSessionStateIsAuthoritative(t *testing.T) {
	s := testServer(t)
	poolID := createInfinitePool(t, s, infinitepb.StockMode_STOCK_MODE_FINITE, 3)
	req := fmt.Sprintf("infinite-authority-%d", time.Now().UnixNano())
	if _, err := s.Draw(testCtx(), &infinitepb.DrawRequest{
		RequestId: req, PoolId: poolID, UserId: 1, Count: 1,
		PaymentMethod: infinitepb.PaymentMethod_PAYMENT_METHOD_WALLET, EngineSeed: testSeed,
	}); err != nil {
		t.Fatalf("draw: %v", err)
	}
	// Simulate legacy drift: game_sessions stays DRAWN, infinite_orders resets to RESERVED.
	if err := s.db.Exec(`UPDATE infinite_orders SET status=? WHERE tenant_id=1 AND request_id=?`,
		orderReserved, req).Error; err != nil {
		t.Fatalf("corrupt legacy status: %v", err)
	}
	got, err := s.GetOrder(testCtx(), &infinitepb.GetOrderRequest{RequestId: req, UserId: 1})
	if err != nil {
		t.Fatalf("get order: %v", err)
	}
	if got.Order.Status != infinitepb.OrderStatus_ORDER_STATUS_DRAWN {
		t.Fatalf("expected DRAWN from game_sessions, got %v", got.Order.Status)
	}
	records, err := s.ListRecords(testCtx(), &infinitepb.ListRecordsRequest{UserId: 1, PoolId: poolID})
	if err != nil {
		t.Fatalf("list records: %v", err)
	}
	if len(records.Records) != 1 || records.Records[0].RequestId != req {
		t.Fatalf("expected record from game_sessions state, got %+v", records.Records)
	}
}
