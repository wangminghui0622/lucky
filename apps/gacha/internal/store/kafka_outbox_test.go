package store

import (
	"context"
	"fmt"
	"testing"
	"time"

	"lucky/pkg/utils/tenantctx"
)

func TestStoreKafkaOutboxLifecycle(t *testing.T) {
	s := testStore(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	eventType := "test.kafka.outbox"
	prefix := fmt.Sprintf("kafka-outbox-test-%d", time.Now().UnixNano())

	insert := `INSERT INTO gashapon_outbox_events
		(tenant_id, event_key, aggregate_id, event_type, payload, status, attempts, publish_attempts, next_at, last_error, created_at, updated_at)
		VALUES (1, ?, ?, ?, '{"test":true}', 0, 0, 0, NOW(), '', NOW(), NOW())`
	for _, key := range []string{prefix + "-1", prefix + "-2"} {
		if err := s.db.Exec(insert, key, prefix, eventType).Error; err != nil {
			t.Fatalf("insert outbox: %v", err)
		}
	}
	t.Cleanup(func() {
		_ = s.db.Exec("DELETE FROM gashapon_outbox_events WHERE tenant_id = 1 AND event_key LIKE ?", prefix+"%").Error
	})

	events, err := s.ClaimKafkaOutboxBatch(ctx, "gashapon_outbox_events", eventType, 10)
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}

	var status, publishAttempts int
	if err := s.db.Table("gashapon_outbox_events").
		Select("status", "publish_attempts").
		Where("tenant_id = 1 AND id = ?", events[0].ID).
		Row().Scan(&status, &publishAttempts); err != nil {
		t.Fatalf("scan claimed event: %v", err)
	}
	if status != 1 || publishAttempts != 1 {
		t.Fatalf("unexpected claimed event status=%d publish_attempts=%d", status, publishAttempts)
	}

	if err := s.MarkKafkaOutboxPublished(ctx, "gashapon_outbox_events", 1, events[0].ID); err != nil {
		t.Fatalf("mark published: %v", err)
	}
	if err := s.CompleteKafkaOutbox(ctx, "gashapon_outbox_events", 1, events[0].ID); err != nil {
		t.Fatalf("complete: %v", err)
	}

	if err := s.RetryKafkaOutboxConsume(ctx, "gashapon_outbox_events", 1, events[1].ID, 0, "test failure", false); err != nil {
		t.Fatalf("retry consume: %v", err)
	}

	var doneStatus, doneAttempts, retryStatus, retryAttempts int
	if err := s.db.Table("gashapon_outbox_events").
		Select("status", "publish_attempts").
		Where("tenant_id = 1 AND id = ?", events[0].ID).
		Row().Scan(&doneStatus, &doneAttempts); err != nil {
		t.Fatalf("scan done event: %v", err)
	}
	if err := s.db.Table("gashapon_outbox_events").
		Select("status", "attempts").
		Where("tenant_id = 1 AND id = ?", events[1].ID).
		Row().Scan(&retryStatus, &retryAttempts); err != nil {
		t.Fatalf("scan retry event: %v", err)
	}
	if doneStatus != 2 || doneAttempts != 0 {
		t.Fatalf("unexpected done event status=%d publish_attempts=%d", doneStatus, doneAttempts)
	}
	if retryStatus != 0 || retryAttempts != 1 {
		t.Fatalf("unexpected retry event status=%d attempts=%d", retryStatus, retryAttempts)
	}
}
