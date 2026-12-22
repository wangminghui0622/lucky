package worker

import (
	"context"
	"fmt"

	"lucky/apps/assets/internal/svc"
	"lucky/pkg/utils/kafka"
)

// Start 启动 assets outbox 的 Kafka 投递任务。
func Start(svcCtx *svc.ServiceContext) (func(), error) {
	cfg := svcCtx.Config.Kafka.Normalize()
	if err := kafka.EnsureTopics(cfg); err != nil {
		return nil, fmt.Errorf("ensure assets kafka topics: %w", err)
	}
	producer, err := kafka.NewProducer(cfg)
	if err != nil {
		return nil, fmt.Errorf("new assets kafka producer: %w", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	if err := kafka.StartOutboxDispatcher(ctx, kafka.OutboxConfig{
		DB:       svcCtx.DB,
		Table:    "outbox_events",
		Source:   "assets",
		Producer: producer,
	}); err != nil {
		cancel()
		_ = producer.Close()
		return nil, err
	}
	// 新事件统一写入 kernel_effects；旧的 outbox_events 投递循环保留用于排空存量。
	if err := kafka.StartKernelEffectOutboxDispatcher(ctx, kafka.KernelEffectOutboxConfig{
		DB:           svcCtx.DB,
		Source:       "assets",
		Producer:     producer,
		AckOnPublish: true,
	}); err != nil {
		cancel()
		_ = producer.Close()
		return nil, err
	}
	return func() {
		cancel()
		_ = producer.Close()
	}, nil
}
