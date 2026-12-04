package store

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"
)

type OutboxEvent struct {
	ID          int64  `gorm:"column:id"`
	EventKey    string `gorm:"column:event_key"`
	AggregateID string `gorm:"column:aggregate_id"`
	EventType   string `gorm:"column:event_type"`
	Payload     string `gorm:"column:payload"`
	Attempts    int32  `gorm:"column:attempts"`
}

func (s *Store) OutboxTenants(ctx context.Context) ([]int64, error) {
	var tenants []int64
	err := s.db.WithContext(ctx).Raw(`SELECT DISTINCT tenant_id FROM gashapon_outbox_events
		WHERE (status = 0 AND next_at <= NOW())
		   OR (status = 1 AND updated_at < DATE_SUB(NOW(), INTERVAL 5 MINUTE))`).Scan(&tenants).Error
	return tenants, err
}

// ClaimOutbox 领取一批待处理事件。processing 超时的事件会先恢复为 pending，
// 避免 worker 崩溃后事件永久卡住。
func (s *Store) ClaimOutbox(ctx context.Context, tenantID int64, eventType string, limit int) ([]OutboxEvent, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	var events []OutboxEvent
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`UPDATE gashapon_outbox_events
			SET status = 0, next_at = NOW()
			WHERE tenant_id = ? AND event_type = ? AND status = 1
			  AND updated_at < DATE_SUB(NOW(), INTERVAL 5 MINUTE)`, tenantID, eventType).Error; err != nil {
			return err
		}
		if err := tx.Raw(`SELECT id, event_key, aggregate_id, event_type, payload, attempts
			FROM gashapon_outbox_events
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
		return tx.Exec(`UPDATE gashapon_outbox_events
			SET status = 1, attempts = attempts + 1, updated_at = NOW()
			WHERE tenant_id = ? AND id IN (`+strings.Join(ids, ",")+`)`, tenantID).Error
	})
	if err != nil {
		return nil, err
	}
	return events, nil
}

func (s *Store) CompleteOutbox(ctx context.Context, tenantID, id int64) error {
	return s.db.WithContext(ctx).Exec(`UPDATE gashapon_outbox_events
		SET status = 2, last_error = '', updated_at = NOW()
		WHERE tenant_id = ? AND id = ?`, tenantID, id).Error
}

func (s *Store) RetryOutbox(ctx context.Context, tenantID, id int64, attempts int32, errMsg string, final bool) error {
	if len(errMsg) > 500 {
		errMsg = errMsg[:500]
	}
	if final {
		return s.db.WithContext(ctx).Exec(`UPDATE gashapon_outbox_events
			SET status = 3, last_error = ?, updated_at = NOW()
			WHERE tenant_id = ? AND id = ?`, errMsg, tenantID, id).Error
	}
	delay := time.Duration(attempts*attempts) * time.Second
	if delay > time.Minute {
		delay = time.Minute
	}
	return s.db.WithContext(ctx).Exec(`UPDATE gashapon_outbox_events
		SET status = 0, last_error = ?, next_at = DATE_ADD(NOW(), INTERVAL ? SECOND), updated_at = NOW()
		WHERE tenant_id = ? AND id = ?`, errMsg, int(delay.Seconds()), tenantID, id).Error
}

func (s *Store) MarkAwardGranted(ctx context.Context, tenantID int64, requestID string, unit int32) error {
	return s.db.WithContext(ctx).Exec(`UPDATE gashapon_awards
		SET grant_status = 1, granted_at = NOW()
		WHERE tenant_id = ? AND request_id = ? AND unit = ?`, tenantID, requestID, unit).Error
}

func itoa(v int64) string {
	if v == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}
