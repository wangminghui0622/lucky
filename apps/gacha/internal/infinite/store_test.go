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
			IsPrize:    true,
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
	for _, q := range []string{
		"DELETE FROM infinite_awards WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM infinite_records WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM infinite_orders WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM infinite_prizes WHERE tenant_id=1 AND pool_id=?",
		"DELETE FROM infinite_pools WHERE tenant_id=1 AND id=?",
	} {
		_ = s.db.WithContext(ctx).Exec(q, poolID).Error
	}
}

func TestInfiniteUnlimitedDraw(t *testing.T) {
	s := testServer(t)
	poolID := createInfinitePool(t, s, infinitepb.StockMode_STOCK_MODE_UNLIMITED, -1)
	req := fmt.Sprintf("infinite-unlimited-%d", time.Now().UnixNano())

	resp, err := s.Draw(testCtx(), &infinitepb.DrawRequest{
		RequestId: req, PoolId: poolID, UserId: 1, Count: 3,
		PaymentMethod: infinitepb.PaymentMethod_PAYMENT_METHOD_WALLET, PaymentId: "pay",
	})
	if err != nil {
		t.Fatalf("draw: %v", err)
	}
	if len(resp.Order.Awards) != 3 {
		t.Fatalf("expected 3 awards, got %d", len(resp.Order.Awards))
	}
	again, err := s.Draw(testCtx(), &infinitepb.DrawRequest{
		RequestId: req, PoolId: poolID, UserId: 1, Count: 3,
		PaymentMethod: infinitepb.PaymentMethod_PAYMENT_METHOD_WALLET,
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
}

func TestInfiniteFiniteStock(t *testing.T) {
	s := testServer(t)
	poolID := createInfinitePool(t, s, infinitepb.StockMode_STOCK_MODE_FINITE, 2)
	req := fmt.Sprintf("infinite-finite-%d", time.Now().UnixNano())
	resp, err := s.Draw(testCtx(), &infinitepb.DrawRequest{
		RequestId: req, PoolId: poolID, UserId: 2, Count: 2,
		PaymentMethod: infinitepb.PaymentMethod_PAYMENT_METHOD_WALLET,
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
		PaymentMethod: infinitepb.PaymentMethod_PAYMENT_METHOD_WALLET,
	})
	if err == nil {
		t.Fatal("expected prize exhausted")
	}
}
