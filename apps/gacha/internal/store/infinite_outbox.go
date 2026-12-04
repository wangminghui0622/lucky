package store

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"
)

type InfiniteOutboxEvent struct {
	ID          int64  `gorm:"column:id"`
	EventKey    string `gorm:"column:event_key"`
	AggregateID string `gorm:"column:aggregate_id"`
	EventType   string `gorm:"column:event_type"`
	Payload     string `gorm:"column:payload"`
	Attempts    int32  `gorm:"column:attempts"`
}

func (s *Store) InfiniteOutboxTenants(ctx context.Context) ([]int64, error) {
	var tenants []int64
	err := s.db.WithContext(ctx).Raw(`SELECT DISTINCT tenant_id FROM infinite_outbox_events
		WHERE (status = 0 AND next_at <= NOW())
		   OR (status = 1 AND updated_at < DATE_SUB(NOW(), INTERVAL 5 MINUTE))`).Scan(&tenants).Error
	return tenants, err
}

func (s *Store) ClaimInfiniteOutbox(ctx context.Context, tenantID int64, eventType string, limit int) ([]InfiniteOutboxEvent, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	var events []InfiniteOutboxEvent
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`UPDATE infinite_outbox_events
			SET status = 0, next_at = NOW()
			WHERE tenant_id = ? AND event_type = ? AND status = 1
			  AND updated_at < DATE_SUB(NOW(), INTERVAL 5 MINUTE)`, tenantID, eventType).Error; err != nil {
			return err
		}
		if err := tx.Raw(`SELECT id, event_key, aggregate_id, event_type, payload, attempts
			FROM infinite_outbox_events
			WHERE tenant_id = ? AND event_type = ? AND status = 0 AND next_at <= NOW()
			ORDER BY id LIMIT ? FOR UPDATE SKIP LOCKED`, tenantID, eventType, limit).Scan(&events).Error; err != nil {
			return err
		}
		if len(events) == 0 {
			return nil
		}
		ids := make([]string, 0, len(events))
		for _, e := range events {
			ids = append(ids, itoa(e.ID))
		}
		return tx.Exec(`UPDATE infinite_outbox_events
			SET status = 1, attempts = attempts + 1, updated_at = NOW()
			WHERE tenant_id = ? AND id IN (`+strings.Join(ids, ",")+`)`, tenantID).Error
	})
	if err != nil {
		return nil, err
	}
	return events, nil
}

func (s *Store) CompleteInfiniteOutbox(ctx context.Context, tenantID, id int64) error {
	return s.db.WithContext(ctx).Exec(`UPDATE infinite_outbox_events
		SET status = 2, last_error = '', updated_at = NOW()
		WHERE tenant_id = ? AND id = ?`, tenantID, id).Error
}

func (s *Store) RetryInfiniteOutbox(ctx context.Context, tenantID, id int64, attempts int32, errMsg string, final bool) error {
	if len(errMsg) > 500 {
		errMsg = errMsg[:500]
	}
	if final {
		return s.db.WithContext(ctx).Exec(`UPDATE infinite_outbox_events
			SET status = 3, last_error = ?, updated_at = NOW()
			WHERE tenant_id = ? AND id = ?`, errMsg, tenantID, id).Error
	}
	delay := time.Duration(attempts*attempts) * time.Second
	if delay > time.Minute {
		delay = time.Minute
	}
	return s.db.WithContext(ctx).Exec(`UPDATE infinite_outbox_events
		SET status = 0, last_error = ?, next_at = DATE_ADD(NOW(), INTERVAL ? SECOND), updated_at = NOW()
		WHERE tenant_id = ? AND id = ?`, errMsg, int(delay.Seconds()), tenantID, id).Error
}

func (s *Store) MarkInfiniteAwardGranted(ctx context.Context, tenantID int64, requestID string, unit int32) error {
	return s.db.WithContext(ctx).Exec(`UPDATE infinite_awards
		SET grant_status = 1, granted_at = NOW()
		WHERE tenant_id = ? AND request_id = ? AND unit = ?`, tenantID, requestID, unit).Error
}
