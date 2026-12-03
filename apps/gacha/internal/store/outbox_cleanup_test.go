package store

import (
	"context"
	"fmt"
	"testing"
	"time"

	"lucky/pkg/utils/tenantctx"
)

func TestStoreCleanupOutbox(t *testing.T) {
	s := testStore(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	prefix := fmt.Sprintf("cleanup-%d", time.Now().UnixNano())
	old := "2000-01-01 00:00:00"
	insert := func(table, eventType string, status int, createdAt string) string {
		key := fmt.Sprintf("%s-%s-%d-%d", prefix, table, status, time.Now().UnixNano())
		err := s.db.WithContext(ctx).Exec(fmt.Sprintf(`INSERT INTO %s
			(tenant_id, event_key, aggregate_id, event_type, payload, status, attempts, next_at, last_error, created_at, updated_at)
			VALUES (1, ?, '', ?, '{}', ?, 0, NOW(), '', ?, ?)`, table),
			key, eventType, status, createdAt, createdAt).Error
		if err != nil {
			t.Fatalf("insert %s: %v", table, err)
		}
		return key
	}
	t.Cleanup(func() {
		for _, table := range []string{"gashapon_outbox_events", "infinite_outbox_events", "match_outbox_events"} {
			_ = s.db.WithContext(ctx).Exec(fmt.Sprintf("DELETE FROM %s WHERE event_key LIKE ?", table), prefix+"%").Error
		}
	})

	// 过期信息事件、过期终态履约事件应删除；过期 PENDING 履约事件和新事件保留。
	insert("gashapon_outbox_events", "draw.completed", 0, old)
	insert("gashapon_outbox_events", "prize.grant", 2, old)
	insert("gashapon_outbox_events", "prize.grant", 0, old)
	insert("gashapon_outbox_events", "draw.completed", 0, time.Now().Format("2006-01-02 15:04:05"))
	insert("infinite_outbox_events", "infinite.draw.completed", 0, old)
	insert("match_outbox_events", "match.final_settled", 0, old)

	if _, err := s.CleanupOutbox(ctx, time.Now().Add(-30*24*time.Hour), 500, 10); err != nil {
		t.Fatalf("cleanup outbox: %v", err)
	}

	var gashapon, infinite, match int64
	_ = s.db.WithContext(ctx).Raw("SELECT COUNT(*) FROM gashapon_outbox_events WHERE event_key LIKE ?", prefix+"%").Scan(&gashapon).Error
	_ = s.db.WithContext(ctx).Raw("SELECT COUNT(*) FROM infinite_outbox_events WHERE event_key LIKE ?", prefix+"%").Scan(&infinite).Error
	_ = s.db.WithContext(ctx).Raw("SELECT COUNT(*) FROM match_outbox_events WHERE event_key LIKE ?", prefix+"%").Scan(&match).Error
	if gashapon != 2 {
		t.Fatalf("expected old pending + new gashapon events to remain, got %d", gashapon)
	}
	if infinite != 0 || match != 0 {
		t.Fatalf("expected old info events removed, infinite=%d match=%d", infinite, match)
	}
}
