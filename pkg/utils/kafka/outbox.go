package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/IBM/sarama"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var outboxTablePattern = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

// OutboxConfig 描述一个“本地 outbox -> Kafka”投递任务。
//
// 适用于 assets / trade 这类只需要可靠发布、不需要在服务内消费的事件。
// 投递成功后直接标记 DONE；失败只累计 publish_attempts 并退避。
type OutboxConfig struct {
	DB        *gorm.DB
	Table     string
	Source    string
	Producer  *Producer
	Interval  time.Duration
	BatchSize int
}

type outboxRow struct {
	ID              int64  `gorm:"column:id"`
	TenantID        int64  `gorm:"column:tenant_id"`
	EventKey        string `gorm:"column:event_key"`
	AggregateID     string `gorm:"column:aggregate_id"`
	EventType       string `gorm:"column:event_type"`
	Payload         string `gorm:"column:payload"`
	PublishAttempts int32  `gorm:"column:publish_attempts"`
}

// OutboxEnvelope 是写入 Kafka 的统一消息体。
type OutboxEnvelope struct {
	Source      string          `json:"source"`
	EventID     int64           `json:"eventId"`
	TenantID    int64           `json:"tenantId"`
	EventKey    string          `json:"eventKey"`
	AggregateID string          `json:"aggregateId"`
	EventType   string          `json:"eventType"`
	Attempts    int32           `json:"attempts,omitempty"`
	Store       string          `json:"store,omitempty"`
	Payload     json.RawMessage `json:"payload"`
}

// StartOutboxDispatcher 启动一个后台 outbox 投递循环。
func StartOutboxDispatcher(ctx context.Context, cfg OutboxConfig) error {
	if cfg.DB == nil {
		return fmt.Errorf("outbox database is required")
	}
	if cfg.Producer == nil {
		return fmt.Errorf("outbox producer is required")
	}
	if strings.TrimSpace(cfg.Source) == "" {
		return fmt.Errorf("outbox source is required")
	}
	if !outboxTablePattern.MatchString(cfg.Table) {
		return fmt.Errorf("invalid outbox table %q", cfg.Table)
	}
	if cfg.Interval <= 0 {
		cfg.Interval = 5 * time.Second
	}
	if cfg.BatchSize <= 0 || cfg.BatchSize > 100 {
		cfg.BatchSize = 20
	}
	if err := validateOutboxSchema(ctx, cfg.DB, cfg.Table); err != nil {
		return err
	}

	go func() {
		ticker := time.NewTicker(cfg.Interval)
		defer ticker.Stop()
		notify := OutboxNotify(cfg.Table)
		dispatchOutbox(ctx, cfg)
		for {
			select {
			case <-ctx.Done():
				return
			case <-notify:
				dispatchOutbox(ctx, cfg)
			case <-ticker.C:
				dispatchOutbox(ctx, cfg)
			}
		}
	}()
	go cleanupOutboxLoop(ctx, cfg)
	logx.Infof("kafka outbox dispatcher started source=%s table=%s", cfg.Source, cfg.Table)
	return nil
}

func validateOutboxSchema(ctx context.Context, db *gorm.DB, table string) error {
	var probe []int64
	if err := db.WithContext(ctx).
		Table(table).
		Limit(1).
		Pluck("publish_attempts", &probe).Error; err != nil {
		return fmt.Errorf("validate outbox table %s: %w", table, err)
	}
	return nil
}

func dispatchOutbox(ctx context.Context, cfg OutboxConfig) {
	for batch := 0; batch < 10; batch++ {
		rows, err := claimOutbox(ctx, cfg)
		if err != nil {
			logx.Errorf("claim outbox source=%s: %v", cfg.Source, err)
			return
		}
		if len(rows) == 0 {
			return
		}
		for i := range rows {
			if err := publishOutbox(ctx, cfg, &rows[i]); err != nil {
				logx.Errorf("publish outbox source=%s id=%d: %v", cfg.Source, rows[i].ID, err)
			}
		}
	}
}

func claimOutbox(ctx context.Context, cfg OutboxConfig) ([]outboxRow, error) {
	var rows []outboxRow
	now := time.Now()
	err := cfg.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 超时回收：进程崩溃后 PROCESSING 状态的行 5 分钟后重新投递。
		if err := tx.Table(cfg.Table).
			Where("status = ? AND updated_at < ?", OutboxStatusProcessing, now.Add(-5*time.Minute)).
			Updates(map[string]any{
				"status":     OutboxStatusPending,
				"next_at":    now,
				"updated_at": now,
			}).Error; err != nil {
			return err
		}
		if err := tx.Table(cfg.Table).
			Where("status = ? AND next_at <= ?", OutboxStatusPending, now).
			Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Order("id").
			Limit(cfg.BatchSize).
			Find(&rows).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		ids := make([]int64, 0, len(rows))
		for _, row := range rows {
			ids = append(ids, row.ID)
		}
		return tx.Table(cfg.Table).
			Where("id IN ?", ids).
			Updates(map[string]any{
				"status":           OutboxStatusProcessing,
				"publish_attempts": gorm.Expr("publish_attempts + 1"),
				"updated_at":       now,
			}).Error
	})
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func publishOutbox(ctx context.Context, cfg OutboxConfig, row *outboxRow) error {
	if !json.Valid([]byte(row.Payload)) {
		_ = cfg.Producer.PublishDLQ(ctx, Message{
			Key:   []byte(fmt.Sprintf("%d:%s", row.TenantID, row.AggregateID)),
			Value: []byte(row.Payload),
			Headers: []sarama.RecordHeader{
				{Key: []byte("source"), Value: []byte(cfg.Source)},
				{Key: []byte("event_type"), Value: []byte(row.EventType)},
				{Key: []byte("dlq_reason"), Value: []byte("invalid outbox payload")},
			},
		})
		return markOutboxFailed(ctx, cfg, row.ID, "invalid outbox payload")
	}

	envelope := OutboxEnvelope{
		Source:      cfg.Source,
		EventID:     row.ID,
		TenantID:    row.TenantID,
		EventKey:    row.EventKey,
		AggregateID: row.AggregateID,
		EventType:   row.EventType,
		Payload:     json.RawMessage(row.Payload),
	}
	body, err := json.Marshal(envelope)
	if err != nil {
		return markOutboxFailed(ctx, cfg, row.ID, "marshal envelope: "+err.Error())
	}

	err = cfg.Producer.Publish(ctx, Message{
		Key:   []byte(fmt.Sprintf("%d:%s", row.TenantID, row.AggregateID)),
		Value: body,
		Headers: []sarama.RecordHeader{
			{Key: []byte("source"), Value: []byte(cfg.Source)},
			{Key: []byte("event_type"), Value: []byte(row.EventType)},
			{Key: []byte("tenant_id"), Value: []byte(fmt.Sprintf("%d", row.TenantID))},
			{Key: []byte("event_id"), Value: []byte(fmt.Sprintf("%d", row.ID))},
		},
	})
	if err != nil {
		return retryOutboxPublish(ctx, cfg, row, err)
	}
	return markOutboxDone(ctx, cfg, row.ID)
}

func markOutboxDone(ctx context.Context, cfg OutboxConfig, id int64) error {
	return cfg.DB.WithContext(ctx).
		Table(cfg.Table).
		Where("id = ? AND status = ?", id, OutboxStatusProcessing).
		Updates(map[string]any{
			"status":           OutboxStatusDone,
			"publish_attempts": 0,
			"last_error":       "",
			"updated_at":       time.Now(),
		}).Error
}

func markOutboxFailed(ctx context.Context, cfg OutboxConfig, id int64, reason string) error {
	return cfg.DB.WithContext(ctx).
		Table(cfg.Table).
		Where("id = ? AND status = ?", id, OutboxStatusProcessing).
		Updates(map[string]any{
			"status":     OutboxStatusFailed,
			"last_error": truncateError(reason),
			"updated_at": time.Now(),
		}).Error
}

func retryOutboxPublish(ctx context.Context, cfg OutboxConfig, row *outboxRow, publishErr error) error {
	delay := outboxBackoff(row.PublishAttempts + 1)
	now := time.Now()
	return cfg.DB.WithContext(ctx).
		Table(cfg.Table).
		Where("id = ? AND status = ?", row.ID, OutboxStatusProcessing).
		Updates(map[string]any{
			"status":     OutboxStatusPending,
			"last_error": truncateError(publishErr.Error()),
			"next_at":    now.Add(delay),
			"updated_at": now,
		}).Error
}

func cleanupOutboxLoop(ctx context.Context, cfg OutboxConfig) {
	cleanupOutbox(ctx, cfg)
	ticker := time.NewTicker(6 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cleanupOutbox(ctx, cfg)
		}
	}
}

func cleanupOutbox(ctx context.Context, cfg OutboxConfig) {
	cutoff := time.Now().Add(-30 * 24 * time.Hour)
	for i := 0; i < 50; i++ {
		var ids []int64
		if err := cfg.DB.WithContext(ctx).
			Table(cfg.Table).
			Where("created_at < ? AND status IN ?", cutoff, []int32{OutboxStatusDone, OutboxStatusFailed}).
			Order("id").
			Limit(1000).
			Pluck("id", &ids).Error; err != nil {
			logx.Errorf("cleanup outbox source=%s: %v", cfg.Source, err)
			return
		}
		if len(ids) == 0 {
			return
		}
		if err := cfg.DB.WithContext(ctx).
			Table(cfg.Table).
			Where("id IN ?", ids).
			Delete(&outboxRow{}).Error; err != nil {
			logx.Errorf("cleanup outbox source=%s: %v", cfg.Source, err)
			return
		}
		if len(ids) < 1000 {
			return
		}
	}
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

func truncateError(value string) string {
	if len(value) <= 500 {
		return value
	}
	return value[:500]
}
