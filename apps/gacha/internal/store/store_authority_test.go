package store

import (
	"context"
	"fmt"
	"testing"
	"time"

	"lucky/pkg/utils/tenantctx"
)

func TestGashaponSessionStateIsAuthoritative(t *testing.T) {
	s := testStore(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	pool := newTestPool(t, s, 5, 1, false)
	req := fmt.Sprintf("gashapon-authority-%d", time.Now().UnixNano())
	if _, err := s.Reserve(ctx, ReserveInput{
		RequestID: req, PoolID: pool.ID, UserID: 1001, Count: 1,
		PaymentMethod: 1, EngineSeed: testEngineSeed,
	}); err != nil {
		t.Fatalf("reserve: %v", err)
	}
	if _, _, err := s.Draw(ctx, DrawInput{RequestID: req, UserID: 1001, PaymentID: "pay-authority"}); err != nil {
		t.Fatalf("draw: %v", err)
	}
	// Simulate legacy drift: game_sessions stays DRAWN, gashapon_orders resets to RESERVED.
	if err := s.db.Exec(`UPDATE gashapon_orders SET status=? WHERE tenant_id=1 AND request_id=?`,
		orderReserved, req).Error; err != nil {
		t.Fatalf("corrupt legacy status: %v", err)
	}
	got, err := s.GetOrder(ctx, req, 1001)
	if err != nil {
		t.Fatalf("get order: %v", err)
	}
	if got.Status != orderDrawn {
		t.Fatalf("expected DRAWN from game_sessions, got %d", got.Status)
	}
	records, err := s.ListRecords(ctx, 1001, pool.ID, 0, 10)
	if err != nil {
		t.Fatalf("list records: %v", err)
	}
	if len(records) != 1 || records[0].RequestID != req || records[0].Status != orderDrawn {
		t.Fatalf("expected record from game_sessions state, got %+v", records)
	}
}

func TestExpireReservedOrderReleasesCapacity(t *testing.T) {
	s := testStore(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	pool := newTestPool(t, s, 2, 1, false)
	req := fmt.Sprintf("gashapon-expire-%d", time.Now().UnixNano())
	if _, err := s.Reserve(ctx, ReserveInput{
		RequestID: req, PoolID: pool.ID, UserID: 1001, Count: 1,
		PaymentMethod: 1, EngineSeed: testEngineSeed,
		ExpireAt: time.Now().Add(-time.Minute),
	}); err != nil {
		t.Fatalf("reserve: %v", err)
	}
	rows, err := s.ListExpiredReservedOrders(context.Background(), 10)
	if err != nil {
		t.Fatalf("list expired: %v", err)
	}
	found := false
	for _, row := range rows {
		if row.TenantID == 1 && row.RequestID == req {
			found = true
		}
	}
	if !found {
		t.Fatalf("expired order not listed: %+v", rows)
	}
	ok, err := s.ExpireReservedOrder(ctx, req)
	if err != nil || !ok {
		t.Fatalf("expire order: ok=%v err=%v", ok, err)
	}
	order, err := s.GetOrder(ctx, req, 1001)
	if err != nil {
		t.Fatalf("get order: %v", err)
	}
	if order.Status != orderExpired {
		t.Fatalf("expected EXPIRED, got %d", order.Status)
	}
	p, err := s.GetPool(ctx, pool.ID, false)
	if err != nil {
		t.Fatalf("get pool: %v", err)
	}
	if p.RemainingTickets != 2 {
		t.Fatalf("expected capacity restored to 2, got %d", p.RemainingTickets)
	}
}
