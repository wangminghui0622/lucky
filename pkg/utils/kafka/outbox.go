package kafka

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/IBM/sarama"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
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
		cfg.Interval = time.Second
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
		dispatchOutbox(ctx, cfg)
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				dispatchOutbox(ctx, cfg)
			}
		}
	}()
	go cleanupOutboxLoop(ctx, cfg)
	logx.Infof("kafka outbox dispatcher started source=%s table=%s", cfg.Source, cfg.Table)
	return nil
}

func cleanupOutboxLoop(ctx context.Context, cfg OutboxConfig) {
	cleanup := func() {
		cutoff := time.Now().Add(-30 * 24 * time.Hour)
		for i := 0; i < 50; i++ {
			res := cfg.DB.WithContext(ctx).Exec(fmt.Sprintf(`DELETE FROM %s
				WHERE created_at < ? AND status IN (2, 3)
				LIMIT 1000`, cfg.Table), cutoff)
			if res.Error != nil {
				logx.Errorf("cleanup outbox source=%s: %v", cfg.Source, res.Error)
				return
			}
			if res.RowsAffected < 1000 {
				return
			}
		}
	}
	cleanup()
	ticker := time.NewTicker(6 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cleanup()
		}
	}
}

func validateOutboxSchema(ctx context.Context, db *gorm.DB, table string) error {
	var probe sql.NullInt64
	if err := db.WithContext(ctx).Raw(fmt.Sprintf(`SELECT publish_attempts FROM %s LIMIT 1`, table)).
		Scan(&probe).Error; err != nil {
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
	err := cfg.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 超时回收：进程崩溃后 status=1 的行 5 分钟后重新投递。
		if err := tx.Exec(fmt.Sprintf(`UPDATE %s
			SET status = 0, next_at = NOW()
			WHERE status = 1 AND updated_at < DATE_SUB(NOW(), INTERVAL 5 MINUTE)`, cfg.Table)).Error; err != nil {
			return err
		}
		if err := tx.Raw(fmt.Sprintf(`SELECT id, tenant_id, event_key, aggregate_id, event_type, payload, publish_attempts
			FROM %s
			WHERE status = 0 AND next_at <= NOW()
			ORDER BY id LIMIT ? FOR UPDATE SKIP LOCKED`, cfg.Table), cfg.BatchSize).Scan(&rows).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		ids := make([]string, 0, len(rows))
		for _, row := range rows {
			ids = append(ids, strconv.FormatInt(row.ID, 10))
		}
		return tx.Exec(fmt.Sprintf(`UPDATE %s
			SET status = 1, publish_attempts = publish_attempts + 1, updated_at = NOW()
			WHERE id IN (%s)`, cfg.Table, strings.Join(ids, ","))).Error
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
			{Key: []byte("tenant_id"), Value: []byte(strconv.FormatInt(row.TenantID, 10))},
			{Key: []byte("event_id"), Value: []byte(strconv.FormatInt(row.ID, 10))},
		},
	})
	if err != nil {
		return retryOutboxPublish(ctx, cfg, row, err)
	}
	return markOutboxDone(ctx, cfg, row.ID)
}

func markOutboxDone(ctx context.Context, cfg OutboxConfig, id int64) error {
	return cfg.DB.WithContext(ctx).Exec(fmt.Sprintf(`UPDATE %s
		SET status = 2, publish_attempts = 0, last_error = '', updated_at = NOW()
		WHERE id = ? AND status = 1`, cfg.Table), id).Error
}

func markOutboxFailed(ctx context.Context, cfg OutboxConfig, id int64, reason string) error {
	return cfg.DB.WithContext(ctx).Exec(fmt.Sprintf(`UPDATE %s
		SET status = 3, last_error = ?, updated_at = NOW()
		WHERE id = ? AND status = 1`, cfg.Table), truncateError(reason), id).Error
}

func retryOutboxPublish(ctx context.Context, cfg OutboxConfig, row *outboxRow, publishErr error) error {
	delay := outboxBackoff(row.PublishAttempts + 1)
	return cfg.DB.WithContext(ctx).Exec(fmt.Sprintf(`UPDATE %s
		SET status = 0, last_error = ?, next_at = DATE_ADD(NOW(), INTERVAL ? SECOND), updated_at = NOW()
		WHERE id = ? AND status = 1`, cfg.Table), truncateError(publishErr.Error()), int(delay.Seconds()), row.ID).Error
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
