package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"lucky/pkg/utils/kernel"

	"github.com/IBM/sarama"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

// KernelEffectOutboxConfig 描述“kernel_effects -> Kafka”的统一发件箱投递任务。
type KernelEffectOutboxConfig struct {
	DB              *gorm.DB
	Source          string
	Producer        *Producer
	Interval        time.Duration
	BatchSize       int
	Lease           time.Duration
	NotifyKey       string
	CleanupInterval time.Duration
	Retention       time.Duration
	// AckOnPublish 表示没有服务内消费者，Kafka 投递成功即完成副作用。
	// gacha 由消费成功后回写 kernel_effects，因此保持 false。
	AckOnPublish bool
}

// StartKernelEffectOutboxDispatcher 启动统一发件箱投递循环。
func StartKernelEffectOutboxDispatcher(ctx context.Context, cfg KernelEffectOutboxConfig) error {
	if cfg.DB == nil {
		return errors.New("kernel effect outbox database is required")
	}
	if cfg.Producer == nil {
		return errors.New("kernel effect outbox producer is required")
	}
	if strings.TrimSpace(cfg.Source) == "" {
		return errors.New("kernel effect outbox source is required")
	}
	if cfg.Interval <= 0 {
		cfg.Interval = 5 * time.Second
	}
	if cfg.BatchSize <= 0 || cfg.BatchSize > 100 {
		cfg.BatchSize = 20
	}
	if cfg.Lease <= 0 {
		cfg.Lease = 5 * time.Minute
	}
	if cfg.NotifyKey == "" {
		cfg.NotifyKey = OutboxNotifyKernelEffects
	}
	if cfg.CleanupInterval <= 0 {
		cfg.CleanupInterval = 6 * time.Hour
	}
	if cfg.Retention <= 0 {
		cfg.Retention = 30 * 24 * time.Hour
	}
	go func() {
		ticker := time.NewTicker(cfg.Interval)
		defer ticker.Stop()
		notify := OutboxNotify(cfg.NotifyKey)
		dispatchKernelEffects(ctx, cfg)
		for {
			select {
			case <-ctx.Done():
				return
			case <-notify:
				dispatchKernelEffects(ctx, cfg)
			case <-ticker.C:
				dispatchKernelEffects(ctx, cfg)
			}
		}
	}()
	go kernelEffectCleanupLoop(ctx, cfg)
	logx.Infof("kernel effect outbox dispatcher started source=%s ack_on_publish=%v", cfg.Source, cfg.AckOnPublish)
	return nil
}

func dispatchKernelEffects(ctx context.Context, cfg KernelEffectOutboxConfig) {
	for batch := 0; batch < 10; batch++ {
		rows, err := kernel.ClaimOutboxEffects(ctx, cfg.DB, cfg.BatchSize, cfg.Lease)
		if err != nil {
			logx.Errorf("claim kernel outbox source=%s: %v", cfg.Source, err)
			return
		}
		if len(rows) == 0 {
			return
		}
		for i := range rows {
			if err := publishKernelEffect(ctx, cfg, &rows[i]); err != nil {
				logx.Errorf("publish kernel outbox source=%s id=%d: %v", cfg.Source, rows[i].ID, err)
			}
		}
	}
}

func publishKernelEffect(ctx context.Context, cfg KernelEffectOutboxConfig, row *kernel.EffectRecord) error {
	var data kernel.OutboxEffect
	if err := json.Unmarshal(row.Payload, &data); err != nil {
		return failKernelEffect(ctx, cfg, row, data, "invalid outbox effect payload: "+err.Error())
	}
	if data.EventType == "" || data.AggregateID == "" || data.EventKey == "" ||
		len(data.Payload) == 0 || !json.Valid(data.Payload) {
		return failKernelEffect(ctx, cfg, row, data, "invalid outbox effect fields")
	}
	source := strings.TrimSpace(data.Source)
	if source == "" {
		source = cfg.Source
	}
	envelope := OutboxEnvelope{
		Source:      source,
		EventID:     row.ID,
		TenantID:    row.TenantID,
		EventKey:    data.EventKey,
		AggregateID: data.AggregateID,
		EventType:   data.EventType,
		Attempts:    row.Attempts,
		Store:       "kernel_effects",
		Payload:     data.Payload,
	}
	body, err := json.Marshal(envelope)
	if err != nil {
		return failKernelEffect(ctx, cfg, row, data, "marshal envelope: "+err.Error())
	}
	err = cfg.Producer.Publish(ctx, Message{
		Key:   []byte(fmt.Sprintf("%d:%s", row.TenantID, data.AggregateID)),
		Value: body,
		Headers: []sarama.RecordHeader{
			{Key: []byte("source"), Value: []byte(source)},
			{Key: []byte("event_type"), Value: []byte(data.EventType)},
			{Key: []byte("tenant_id"), Value: []byte(fmt.Sprintf("%d", row.TenantID))},
			{Key: []byte("event_id"), Value: []byte(fmt.Sprintf("%d", row.ID))},
			{Key: []byte("store"), Value: []byte("kernel_effects")},
		},
	})
	if err != nil {
		if retryErr := kernel.RetryOutboxEffectPublish(ctx, cfg.DB, row.TenantID, row.ID, 5*time.Second, err.Error()); retryErr != nil {
			return errors.Join(err, retryErr)
		}
		return err
	}
	if cfg.AckOnPublish {
		if err := kernel.CompleteOutboxEffect(ctx, cfg.DB, row.TenantID, row.ID); err != nil {
			return fmt.Errorf("complete kernel effect %d: %w", row.ID, err)
		}
	}
	return nil
}

func failKernelEffect(ctx context.Context, cfg KernelEffectOutboxConfig, row *kernel.EffectRecord,
	data kernel.OutboxEffect, reason string) error {
	if cfg.Producer != nil {
		headers := []sarama.RecordHeader{
			{Key: []byte("source"), Value: []byte(cfg.Source)},
			{Key: []byte("event_type"), Value: []byte(data.EventType)},
			{Key: []byte("dlq_reason"), Value: []byte(reason)},
		}
		if publishErr := cfg.Producer.PublishDLQ(ctx, Message{
			Key:     []byte(fmt.Sprintf("%d:%s", row.TenantID, data.AggregateID)),
			Value:   row.Payload,
			Headers: headers,
		}); publishErr != nil {
			logx.Errorf("publish kernel outbox DLQ id=%d: %v", row.ID, publishErr)
		}
	}
	if err := kernel.FailOutboxEffect(ctx, cfg.DB, row.TenantID, row.ID, reason); err != nil {
		return errors.Join(errors.New(reason), err)
	}
	return nil
}

func kernelEffectCleanupLoop(ctx context.Context, cfg KernelEffectOutboxConfig) {
	run := func() {
		cutoff := time.Now().UTC().Add(-cfg.Retention)
		if _, err := kernel.CleanupOutboxEffects(ctx, cfg.DB, cutoff, 1000, 50); err != nil {
			logx.Errorf("cleanup kernel outbox source=%s: %v", cfg.Source, err)
		}
	}
	run()
	ticker := time.NewTicker(cfg.CleanupInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			run()
		}
	}
}
