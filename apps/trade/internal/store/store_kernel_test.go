package store

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"lucky/pkg/utils/tenantctx"
)

func TestStoreOrderTransitionsWriteKernelAggregateAndEvents(t *testing.T) {
	s := testStore(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	requestID := fmt.Sprintf("trade-kernel-test-%d", time.Now().UnixNano())
	t.Cleanup(func() {
		_ = s.db.Exec(`DELETE FROM kernel_aggregate_events WHERE tenant_id=? AND aggregate_key=?`, 1, requestID).Error
		_ = s.db.Exec(`DELETE FROM kernel_aggregates WHERE tenant_id=? AND aggregate_key=?`, 1, requestID).Error
		_ = s.db.Where("tenant_id = ? AND request_id = ?", 1, requestID).Delete(&OrderStateLog{}).Error
		_ = s.db.Where("tenant_id = ? AND request_id = ?", 1, requestID).Delete(&Order{}).Error
	})
	if _, err := s.Create(ctx, requestID, "key-k", "hash-k", 1001, 1000001, 1, 1, 100, 1, 0, false, "{}", "{}", strings.Repeat("k", 64), time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := s.MarkPaying(ctx, requestID, 100, "pay-k"); err != nil {
		t.Fatalf("mark paying: %v", err)
	}
	if err := s.Grant(ctx, requestID, 100, OrderStatusPaying); err != nil {
		t.Fatalf("grant: %v", err)
	}
	var state int32
	var version int64
	if err := s.db.Raw(`SELECT state, version FROM kernel_aggregates
		WHERE tenant_id=? AND aggregate_type=? AND aggregate_key=?`, 1, OrderAggregateType, requestID).
		Row().Scan(&state, &version); err != nil {
		t.Fatalf("load kernel aggregate: %v", err)
	}
	if state != OrderStatusGranted || version != 2 {
		t.Fatalf("unexpected kernel aggregate state=%d version=%d", state, version)
	}
	var events int64
	if err := s.db.Raw(`SELECT COUNT(*) FROM kernel_aggregate_events
		WHERE tenant_id=? AND aggregate_key=? AND event_type='trade.order.transition'`, 1, requestID).
		Scan(&events).Error; err != nil {
		t.Fatalf("count kernel events: %v", err)
	}
	if events != 2 {
		t.Fatalf("expected 2 kernel events, got %d", events)
	}
}
