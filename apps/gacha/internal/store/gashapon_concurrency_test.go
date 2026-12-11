package store

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"lucky/pkg/utils/tenantctx"
)

func TestStoreConcurrentReserveSameRequest(t *testing.T) {
	s := testStore(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	pool := newTestPool(t, s, 5, 1, false)
	req := fmt.Sprintf("gashapon-same-request-%d", time.Now().UnixNano())
	const workers = 10
	orders := make([]*Order, workers)
	errs := make([]error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			orders[i], errs[i] = s.Reserve(ctx, ReserveInput{
				RequestID: req, PoolID: pool.ID, UserID: 1001, Count: 1,
				PaymentMethod: 1, EngineSeed: testEngineSeed,
			})
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("worker %d reserve: %v", i, err)
		}
		if orders[i].ID != orders[0].ID {
			t.Fatalf("worker %d got order %d, want %d", i, orders[i].ID, orders[0].ID)
		}
	}
	var count int64
	if err := s.db.Raw(`SELECT COUNT(*) FROM gashapon_orders
		WHERE tenant_id=1 AND request_id=?`, req).Scan(&count).Error; err != nil {
		t.Fatalf("count orders: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 order, got %d", count)
	}
	p, err := s.GetPool(ctx, pool.ID, false)
	if err != nil {
		t.Fatalf("get pool: %v", err)
	}
	if p.RemainingTickets != 4 {
		t.Fatalf("expected remaining 4, got %d", p.RemainingTickets)
	}
}

func TestStoreConcurrentDrawSameRequest(t *testing.T) {
	s := testStore(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	pool := newTestPool(t, s, 5, 1, false)
	req := fmt.Sprintf("gashapon-same-draw-%d", time.Now().UnixNano())
	if _, err := s.Reserve(ctx, ReserveInput{
		RequestID: req, PoolID: pool.ID, UserID: 1001, Count: 1,
		PaymentMethod: 1, EngineSeed: testEngineSeed,
	}); err != nil {
		t.Fatalf("reserve: %v", err)
	}
	const workers = 10
	awards := make([]int, workers)
	errs := make([]error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, result, err := s.Draw(ctx, DrawInput{
				RequestID: req, UserID: 1001, PaymentID: "pay-concurrent",
			})
			awards[i] = len(result)
			errs[i] = err
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("worker %d draw: %v", i, err)
		}
		if awards[i] != 1 {
			t.Fatalf("worker %d awards=%d, want 1", i, awards[i])
		}
	}
	var awardCount int64
	if err := s.db.Raw(`SELECT COUNT(*) FROM gashapon_awards
		WHERE tenant_id=1 AND request_id=?`, req).Scan(&awardCount).Error; err != nil {
		t.Fatalf("count awards: %v", err)
	}
	if awardCount != 1 {
		t.Fatalf("expected 1 award, got %d", awardCount)
	}
}
