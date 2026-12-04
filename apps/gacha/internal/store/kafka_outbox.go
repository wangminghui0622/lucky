package store

import (
	"context"
	"fmt"
	"time"

	"lucky/pkg/utils/kafka"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// KafkaOutboxEvent 是三种玩法共用的 outbox 投递视图。
//
// attempts 表示业务消费失败次数；publishAttempts 表示 Kafka 投递失败次数。
// 两者分开计数，避免 broker 短暂不可用把业务消息直接打成死信。
type KafkaOutboxEvent struct {
	ID              int64  `gorm:"column:id"`
	TenantID        int64  `gorm:"column:tenant_id"`
	EventKey        string `gorm:"column:event_key"`
	AggregateID     string `gorm:"column:aggregate_id"`
	EventType       string `gorm:"column:event_type"`
	Payload         string `gorm:"column:payload"`
	Attempts        int32  `gorm:"column:attempts"`
	PublishAttempts int32  `gorm:"column:publish_attempts"`
}

var kafkaOutboxTables = map[string]struct{}{
	"gashapon_outbox_events": {},
	"infinite_outbox_events": {},
	"match_outbox_events":    {},
}

// ClaimKafkaOutboxBatch 跨租户认领一批待投递 Kafka 的 outbox 事件。
//
// 只增加 publish_attempts，不碰 attempts；业务消费失败由消费者侧单独累计。
//
// 不按 tenant 分组，避免每秒扫描 tenant_id 并逐租户 claim；tenant_id 已包含在事件里。
func (s *Store) ClaimKafkaOutboxBatch(ctx context.Context, table, eventType string, limit int) ([]KafkaOutboxEvent, error) {
	if err := validateOutboxTable(table); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	now := time.Now()
	var events []KafkaOutboxEvent
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// PROCESSING 超时回收：消费者崩溃时，5 分钟后重新允许投递。
		if err := tx.Table(table).
			Where("event_type = ? AND status = ? AND updated_at < ?", eventType, kafka.OutboxStatusProcessing, now.Add(-5*time.Minute)).
			Updates(map[string]any{
				"status":     kafka.OutboxStatusPending,
				"next_at":    now,
				"updated_at": now,
			}).Error; err != nil {
			return err
		}
		if err := tx.Table(table).
			Where("event_type = ? AND status = ? AND next_at <= ?", eventType, kafka.OutboxStatusPending, now).
			Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Order("id").
			Limit(limit).
			Find(&events).Error; err != nil {
			return err
		}
		if len(events) == 0 {
			return nil
		}
		ids := make([]int64, 0, len(events))
		for _, event := range events {
			ids = append(ids, event.ID)
		}
		return tx.Table(table).
			Where("id IN ?", ids).
			Updates(map[string]any{
				"status":           kafka.OutboxStatusProcessing,
				"publish_attempts": gorm.Expr("publish_attempts + 1"),
				"updated_at":       now,
			}).Error
	})
	if err != nil {
		return nil, err
	}
	return events, nil
}

// MarkKafkaOutboxPublished 标记 Kafka 投递成功，并把投递重试计数清零。
// 这里保持 PROCESSING，由消费者成功后置为 DONE；消费者崩溃时由 ClaimKafkaOutboxBatch 的
// 5 分钟超时回收重新投递，保证 at-least-once。
func (s *Store) MarkKafkaOutboxPublished(ctx context.Context, table string, tenantID, id int64) error {
	if err := validateOutboxTable(table); err != nil {
		return err
	}
	return s.db.WithContext(ctx).
		Table(table).
		Where("tenant_id = ? AND id = ? AND status = ?", tenantID, id, kafka.OutboxStatusProcessing).
		Updates(map[string]any{
			"status":           kafka.OutboxStatusProcessing,
			"publish_attempts": 0,
			"updated_at":       time.Now(),
		}).Error
}

// RetryKafkaOutboxPublish 处理 Kafka 投递失败：只累计 publish_attempts 并退避，
// 不把消息打成死信。Kafka 恢复后会自动继续投递。
func (s *Store) RetryKafkaOutboxPublish(ctx context.Context, table string, tenantID, id int64, attempts int32, errMsg string) error {
	if err := validateOutboxTable(table); err != nil {
		return err
	}
	errMsg = truncateOutboxError(errMsg)
	delay := outboxBackoff(attempts)
	now := time.Now()
	return s.db.WithContext(ctx).
		Table(table).
		Where("tenant_id = ? AND id = ? AND status = ?", tenantID, id, kafka.OutboxStatusProcessing).
		Updates(map[string]any{
			"status":     kafka.OutboxStatusPending,
			"last_error": errMsg,
			"next_at":    now.Add(delay),
			"updated_at": now,
		}).Error
}

// RetryKafkaOutboxConsume 处理业务消费失败：累计 attempts，并在达到上限时置为死信。
func (s *Store) RetryKafkaOutboxConsume(ctx context.Context, table string, tenantID, id int64, attempts int32, errMsg string, final bool) error {
	if err := validateOutboxTable(table); err != nil {
		return err
	}
	errMsg = truncateOutboxError(errMsg)
	next := attempts + 1
	now := time.Now()
	if final {
		return s.db.WithContext(ctx).
			Table(table).
			Where("tenant_id = ? AND id = ? AND status IN ?", tenantID, id, []int32{kafka.OutboxStatusPending, kafka.OutboxStatusProcessing}).
			Updates(map[string]any{
				"status":     kafka.OutboxStatusFailed,
				"attempts":   next,
				"last_error": errMsg,
				"updated_at": now,
			}).Error
	}
	delay := outboxBackoff(next)
	return s.db.WithContext(ctx).
		Table(table).
		Where("tenant_id = ? AND id = ? AND status IN ?", tenantID, id, []int32{kafka.OutboxStatusPending, kafka.OutboxStatusProcessing}).
		Updates(map[string]any{
			"status":     kafka.OutboxStatusPending,
			"attempts":   next,
			"last_error": errMsg,
			"next_at":    now.Add(delay),
			"updated_at": now,
		}).Error
}

func (s *Store) CompleteKafkaOutbox(ctx context.Context, table string, tenantID, id int64) error {
	if err := validateOutboxTable(table); err != nil {
		return err
	}
	return s.db.WithContext(ctx).
		Table(table).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Updates(map[string]any{
			"status":     kafka.OutboxStatusDone,
			"last_error": "",
			"updated_at": time.Now(),
		}).Error
}

func validateOutboxTable(table string) error {
	if _, ok := kafkaOutboxTables[table]; !ok {
		return fmt.Errorf("unknown outbox table %q", table)
	}
	return nil
}

func outboxBackoff(attempts int32) time.Duration {
	if attempts <= 0 {
		return 0
	}
	delay := time.Duration(attempts*attempts) * time.Second
	if delay > time.Minute {
		delay = time.Minute
	}
	return delay
}

func truncateOutboxError(value string) string {
	if len(value) <= 500 {
		return value
	}
	return value[:500]
}
