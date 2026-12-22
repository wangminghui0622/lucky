package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"lucky/apps/gacha/internal/store"
	"lucky/apps/gacha/internal/svc"
	"lucky/pkg/utils/kafka"

	"github.com/IBM/sarama"
	"github.com/zeromicro/go-zero/core/logx"
)

const (
	// Kafka 消息来源，对应 gacha 的三张 outbox 表。
	kafkaSourceGashapon = "gashapon" // 吉祥赏
	kafkaSourceInfinite = "infinite" // 无限赏
	kafkaSourceMatch    = "match"    // 对对碰

	// outbox 扫描间隔。
	kafkaDispatchInterval = 5 * time.Second
)

var kafkaSourceTables = map[string]string{
	kafkaSourceGashapon: "gashapon_outbox_events",
	kafkaSourceInfinite: "infinite_outbox_events",
	kafkaSourceMatch:    "match_outbox_events",
}

// outboxEnvelope 是写入 Kafka 的统一消息体。
// key 使用 tenant_id:aggregate_id，保证同一订单/会话的消息进入同一分区。
type outboxEnvelope struct {
	Source      string          `json:"source"`
	EventID     int64           `json:"eventId"`
	TenantID    int64           `json:"tenantId"`
	EventKey    string          `json:"eventKey"`
	AggregateID string          `json:"aggregateId"`
	EventType   string          `json:"eventType"`
	Attempts    int32           `json:"attempts"`
	Store       string          `json:"store,omitempty"`
	Payload     json.RawMessage `json:"payload"`
}

func startKafka(svcCtx *svc.ServiceContext) error {
	cfg := svcCtx.Config.Kafka.Normalize()
	if err := kafka.EnsureTopics(cfg); err != nil {
		return fmt.Errorf("ensure kafka topics: %w", err)
	}
	producer, err := kafka.NewProducer(cfg)
	if err != nil {
		return fmt.Errorf("new kafka producer: %w", err)
	}
	consumer, err := kafka.NewConsumer(cfg, &kafkaOutboxHandler{svcCtx: svcCtx, producer: producer})
	if err != nil {
		_ = producer.Close()
		return fmt.Errorf("new kafka consumer: %w", err)
	}

	go func() {
		if err := consumer.Start(context.Background()); err != nil {
			logx.Errorf("kafka consumer stopped: %v", err)
		}
	}()

	go func() {
		ticker := time.NewTicker(kafkaDispatchInterval)
		defer ticker.Stop()
		notify := kafka.OutboxNotify(kafka.OutboxNotifyGacha)
		dispatchKafka(svcCtx, producer)
		for {
			select {
			case <-notify:
				dispatchKafka(svcCtx, producer)
			case <-ticker.C:
				dispatchKafka(svcCtx, producer)
			}
		}
	}()

	// 新事件统一写入 kernel_effects；旧的 gacha outbox 投递循环继续保留用于排空存量。
	if err := kafka.StartKernelEffectOutboxDispatcher(context.Background(), kafka.KernelEffectOutboxConfig{
		DB:           svcCtx.DB,
		Source:       "gacha",
		Producer:     producer,
		AckOnPublish: false,
	}); err != nil {
		return fmt.Errorf("start kernel effect outbox dispatcher: %w", err)
	}

	logx.Infof("kafka outbox worker started brokers=%v topic=%s group=%s",
		cfg.BrokerList(), cfg.Topic, cfg.ConsumerGroup)
	return nil
}

func dispatchKafka(svcCtx *svc.ServiceContext, producer *kafka.Producer) {
	dispatchKafkaSource(svcCtx, producer, kafkaSourceGashapon, eventPrizeGrant)
	dispatchKafkaSource(svcCtx, producer, kafkaSourceInfinite, eventInfinitePrizeGrant)
	dispatchKafkaSource(svcCtx, producer, kafkaSourceMatch, matchEventPrizeGrant)
	dispatchKafkaSource(svcCtx, producer, kafkaSourceMatch, matchEventChampionPayoutLegacy)
	dispatchKafkaSource(svcCtx, producer, kafkaSourceMatch, matchEventKingReward)
}

func dispatchKafkaSource(svcCtx *svc.ServiceContext, producer *kafka.Producer, source, eventType string) {
	table := kafkaSourceTables[source]
	ctx := context.Background()
	for batch := 0; batch < 10; batch++ {
		events, err := svcCtx.Store.ClaimKafkaOutboxBatch(ctx, table, eventType, batchSize)
		if err != nil {
			logx.Errorf("claim kafka outbox source=%s: %v", source, err)
			return
		}
		if len(events) == 0 {
			return
		}
		for i := range events {
			event := &events[i]
			tenantID := event.TenantID
			if !json.Valid([]byte(event.Payload)) {
				logx.Errorf("invalid kafka outbox payload source=%s id=%d", source, event.ID)
				_ = svcCtx.Store.RetryKafkaOutboxConsume(ctx, table, tenantID, event.ID,
					event.Attempts, "invalid outbox payload", true)
				continue
			}
			if err := publishKafkaEvent(producer, source, event); err != nil {
				logx.Errorf("publish kafka outbox source=%s id=%d: %v", source, event.ID, err)
				if retryErr := svcCtx.Store.RetryKafkaOutboxPublish(ctx, table, tenantID, event.ID,
					event.PublishAttempts+1, err.Error()); retryErr != nil {
					logx.Errorf("retry kafka publish source=%s id=%d: %v", source, event.ID, retryErr)
				}
				continue
			}
			if err := svcCtx.Store.MarkKafkaOutboxPublished(ctx, table, tenantID, event.ID); err != nil {
				logx.Errorf("mark kafka published source=%s id=%d: %v", source, event.ID, err)
			}
		}
	}
}

func publishKafkaEvent(producer *kafka.Producer, source string, event *store.KafkaOutboxEvent) error {
	if !json.Valid([]byte(event.Payload)) {
		return fmt.Errorf("invalid outbox payload")
	}
	envelope := outboxEnvelope{
		Source:      source,
		EventID:     event.ID,
		TenantID:    event.TenantID,
		EventKey:    event.EventKey,
		AggregateID: event.AggregateID,
		EventType:   event.EventType,
		Attempts:    event.Attempts,
		Payload:     json.RawMessage(event.Payload),
	}
	body, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	return producer.Publish(context.Background(), kafka.Message{
		Key:   []byte(fmt.Sprintf("%d:%s", event.TenantID, event.AggregateID)),
		Value: body,
		Headers: []sarama.RecordHeader{
			{Key: []byte("source"), Value: []byte(source)},
			{Key: []byte("event_type"), Value: []byte(event.EventType)},
			{Key: []byte("tenant_id"), Value: []byte(strconv.FormatInt(event.TenantID, 10))},
			{Key: []byte("event_id"), Value: []byte(strconv.FormatInt(event.ID, 10))},
		},
	})
}

type kafkaOutboxHandler struct {
	svcCtx   *svc.ServiceContext
	producer *kafka.Producer
}

func (h *kafkaOutboxHandler) Handle(ctx context.Context, msg *sarama.ConsumerMessage) error {
	var envelope outboxEnvelope
	if err := json.Unmarshal(msg.Value, &envelope); err != nil {
		if dlqErr := h.publishDLQ(ctx, msg, "invalid envelope: "+err.Error()); dlqErr != nil {
			return dlqErr
		}
		return nil
	}
	table, ok := kafkaSourceTables[envelope.Source]
	if !ok || envelope.EventID <= 0 || envelope.TenantID <= 0 {
		if dlqErr := h.publishDLQ(ctx, msg, "invalid envelope fields"); dlqErr != nil {
			return dlqErr
		}
		return nil
	}
	if !validEventType(envelope.Source, envelope.EventType) {
		if dlqErr := h.publishDLQ(ctx, msg, "unexpected event type: "+envelope.EventType); dlqErr != nil {
			return dlqErr
		}
		return nil
	}
	deadLetter := func(dlqCtx context.Context, reason string) error {
		return h.publishDLQ(dlqCtx, msg, reason)
	}
	var ops outboxOps
	if envelope.Store == "kernel_effects" {
		ops = kernelOps(h.svcCtx.Store, deadLetter)
	} else {
		ops = kafkaOps(h.svcCtx.Store, table, deadLetter)
	}

	switch envelope.Source {
	case kafkaSourceGashapon:
		event := &store.OutboxEvent{
			ID:          envelope.EventID,
			EventKey:    envelope.EventKey,
			AggregateID: envelope.AggregateID,
			EventType:   envelope.EventType,
			Payload:     string(envelope.Payload),
			Attempts:    envelope.Attempts,
		}
		return process(h.svcCtx, envelope.TenantID, event, ops)
	case kafkaSourceInfinite:
		event := &store.InfiniteOutboxEvent{
			ID:          envelope.EventID,
			EventKey:    envelope.EventKey,
			AggregateID: envelope.AggregateID,
			EventType:   envelope.EventType,
			Payload:     string(envelope.Payload),
			Attempts:    envelope.Attempts,
		}
		return processInfinite(h.svcCtx, envelope.TenantID, event, ops)
	case kafkaSourceMatch:
		event := &matchOutboxEvent{
			ID:          envelope.EventID,
			TenantID:    envelope.TenantID,
			AggregateID: envelope.AggregateID,
			EventType:   envelope.EventType,
			Payload:     string(envelope.Payload),
			Attempts:    envelope.Attempts,
		}
		return processMatchEvent(h.svcCtx, envelope.TenantID, event, ops)
	default:
		if dlqErr := h.publishDLQ(ctx, msg, "unknown source: "+envelope.Source); dlqErr != nil {
			return dlqErr
		}
		return nil
	}
}

func validEventType(source, eventType string) bool {
	switch source {
	case kafkaSourceGashapon:
		return eventType == eventPrizeGrant
	case kafkaSourceInfinite:
		return eventType == eventInfinitePrizeGrant
	case kafkaSourceMatch:
		return eventType == matchEventPrizeGrant || eventType == matchEventChampionPayoutLegacy || eventType == matchEventKingReward
	default:
		return false
	}
}

func (h *kafkaOutboxHandler) publishDLQ(ctx context.Context, msg *sarama.ConsumerMessage, reason string) error {
	if h.producer == nil {
		return errors.New("kafka producer is not configured")
	}
	headers := []sarama.RecordHeader{
		{Key: []byte("dlq_reason"), Value: []byte(reason)},
		{Key: []byte("source_topic"), Value: []byte(msg.Topic)},
		{Key: []byte("source_partition"), Value: []byte(strconv.FormatInt(int64(msg.Partition), 10))},
		{Key: []byte("source_offset"), Value: []byte(strconv.FormatInt(msg.Offset, 10))},
	}
	for _, header := range msg.Headers {
		if header != nil {
			headers = append(headers, *header)
		}
	}
	if err := h.producer.PublishDLQ(ctx, kafka.Message{Key: msg.Key, Value: msg.Value, Headers: headers}); err != nil {
		return fmt.Errorf("publish kafka dlq topic=%s partition=%d offset=%d: %w",
			msg.Topic, msg.Partition, msg.Offset, err)
	}
	return nil
}
