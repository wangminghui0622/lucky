package infinite

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	infinitepb "lucky/apps/gacha/infinite"
)

func TestInfiniteConcurrentFiniteStock(t *testing.T) {
	s := testServer(t)
	poolID := createInfinitePool(t, s, infinitepb.StockMode_STOCK_MODE_FINITE, 10)
	const workers = 30
	var success int64
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := s.Draw(testCtx(), &infinitepb.DrawRequest{
				RequestId: fmt.Sprintf("infinite-concurrent-%d-%d", time.Now().UnixNano(), i),
				PoolId:    poolID, UserId: int64(i + 1), Count: 1,
				PaymentMethod: infinitepb.PaymentMethod_PAYMENT_METHOD_WALLET, EngineSeed: testSeed,
			})
			if err == nil {
				atomic.AddInt64(&success, 1)
			}
		}(i)
	}
	wg.Wait()
	if success != 10 {
		t.Fatalf("expected 10 successful draws, got %d", success)
	}
	var remaining int32
	if err := s.db.Raw(`SELECT remaining FROM infinite_prizes
		WHERE tenant_id=1 AND pool_id=? ORDER BY prize_index LIMIT 1`, poolID).Scan(&remaining).Error; err != nil {
		t.Fatalf("load remaining: %v", err)
	}
	if remaining != 0 {
		t.Fatalf("expected stock 0, got %d", remaining)
	}
}

func TestInfiniteConcurrentIdempotent(t *testing.T) {
	s := testServer(t)
	poolID := createInfinitePool(t, s, infinitepb.StockMode_STOCK_MODE_FINITE, 10)
	requestID := fmt.Sprintf("infinite-idempotent-concurrent-%d", time.Now().UnixNano())
	const workers = 10
	var wg sync.WaitGroup
	awards := make([]int, workers)
	errors := make([]error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			resp, err := s.Draw(testCtx(), &infinitepb.DrawRequest{
				RequestId: requestID, PoolId: poolID, UserId: 1, Count: 2,
				PaymentMethod: infinitepb.PaymentMethod_PAYMENT_METHOD_WALLET, EngineSeed: testSeed,
			})
			if err == nil {
				awards[i] = len(resp.Order.Awards)
			}
			errors[i] = err
		}(i)
	}
	wg.Wait()
	for i, err := range errors {
		if err != nil {
			t.Fatalf("worker %d failed: %v", i, err)
		}
		if awards[i] != 2 {
			t.Fatalf("worker %d awards=%d, want 2", i, awards[i])
		}
	}
	var orders int64
	if err := s.db.Raw(`SELECT COUNT(*) FROM infinite_orders
		WHERE tenant_id=1 AND request_id=?`, requestID).Scan(&orders).Error; err != nil {
		t.Fatalf("count orders: %v", err)
	}
	if orders != 1 {
		t.Fatalf("expected 1 order, got %d", orders)
	}
	var remaining int32
	if err := s.db.Raw(`SELECT remaining FROM infinite_prizes
		WHERE tenant_id=1 AND pool_id=? ORDER BY prize_index LIMIT 1`, poolID).Scan(&remaining).Error; err != nil {
		t.Fatalf("load remaining: %v", err)
	}
	if remaining != 8 {
		t.Fatalf("expected stock 8 after 2 draws, got %d", remaining)
	}
}
