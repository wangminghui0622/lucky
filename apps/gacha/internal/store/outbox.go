package store

import (
	"context"
)

type OutboxEvent struct {
	ID          int64  `gorm:"column:id"`
	EventKey    string `gorm:"column:event_key"`
	AggregateID string `gorm:"column:aggregate_id"`
	EventType   string `gorm:"column:event_type"`
	Payload     string `gorm:"column:payload"`
	Attempts    int32  `gorm:"column:attempts"`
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
