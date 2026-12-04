package store

import (
	"context"
	"time"
)

type InfiniteOutboxEvent struct {
	ID          int64  `gorm:"column:id"`
	EventKey    string `gorm:"column:event_key"`
	AggregateID string `gorm:"column:aggregate_id"`
	EventType   string `gorm:"column:event_type"`
	Payload     string `gorm:"column:payload"`
	Attempts    int32  `gorm:"column:attempts"`
}

func (s *Store) MarkInfiniteAwardGranted(ctx context.Context, tenantID int64, requestID string, unit int32) error {
	return s.db.WithContext(ctx).
		Table("infinite_awards").
		Where("tenant_id = ? AND request_id = ? AND unit = ?", tenantID, requestID, unit).
		Updates(map[string]any{
			"grant_status": AwardGrantGranted,
			"granted_at":   time.Now(),
		}).Error
}
