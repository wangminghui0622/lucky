package kafka

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/IBM/sarama"
	"github.com/zeromicro/go-zero/core/logx"
)

// Kafka 4.4 broker 向下兼容；Sarama v1.60 支持到 4.3 协议。
var kafkaVersion = sarama.V4_3_1_0

func init() {
	sarama.Logger = saramaLogger{}
}

// EnsureTopics 在启动时确保主 topic 和 DLQ topic 存在。
// 如果 broker 开启了自动建 topic，这里也会是幂等 no-op。
func EnsureTopics(cfg Config) error {
	cfg = cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return err
	}

	sc := sarama.NewConfig()
	sc.Version = kafkaVersion
	sc.ClientID = cfg.ClientID

	admin, err := sarama.NewClusterAdmin(cfg.BrokerList(), sc)
	if err != nil {
		return err
	}
	defer func() { _ = admin.Close() }()

	detail := &sarama.TopicDetail{
		NumPartitions:     cfg.Partitions,
		ReplicationFactor: cfg.ReplicationFactor,
	}
	topics, err := admin.ListTopics()
	if err != nil {
		return err
	}
	for _, topic := range []string{cfg.Topic, cfg.DLQTopic} {
		if _, ok := topics[topic]; ok {
			continue
		}
		if err := admin.CreateTopic(topic, detail, false); err != nil && !errors.Is(err, sarama.ErrTopicAlreadyExists) {
			return fmt.Errorf("create kafka topic %s: %w", topic, err)
		}
	}
	return nil
}

type saramaLogger struct{}

func (saramaLogger) Print(v ...any) {
	logx.Info(v...)
}

func (saramaLogger) Printf(format string, v ...any) {
	logx.Infof(format, v...)
}

func (saramaLogger) Println(v ...any) {
	logx.Info(v...)
}

// Message 是生产者发送的单条 Kafka 消息。
type Message struct {
	Key     []byte
	Value   []byte
	Headers []sarama.RecordHeader
}

// Producer 是线程安全的同步生产者，开启幂等和 acks=all。
type Producer struct {
	producer sarama.SyncProducer
	topic    string
	dlqTopic string
}

func NewProducer(cfg Config) (*Producer, error) {
	cfg = cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	sc := sarama.NewConfig()
	sc.Version = kafkaVersion
	sc.ClientID = cfg.ClientID
	sc.Net.MaxOpenRequests = 1
	sc.Metadata.Retry.Max = 10
	sc.Metadata.Retry.Backoff = 500 * time.Millisecond
	sc.Producer.RequiredAcks = sarama.WaitForAll
	sc.Producer.Retry.Max = 10
	sc.Producer.Retry.Backoff = 500 * time.Millisecond
	sc.Producer.Return.Successes = true
	sc.Producer.Idempotent = true
	sc.Producer.Compression = sarama.CompressionSnappy

	producer, err := sarama.NewSyncProducer(cfg.BrokerList(), sc)
	if err != nil {
		return nil, err
	}
	return &Producer{producer: producer, topic: cfg.Topic, dlqTopic: cfg.DLQTopic}, nil
}

func (p *Producer) Publish(ctx context.Context, msg Message) error {
	return p.send(ctx, p.topic, msg)
}

func (p *Producer) PublishDLQ(ctx context.Context, msg Message) error {
	return p.send(ctx, p.dlqTopic, msg)
}

func (p *Producer) send(ctx context.Context, topic string, msg Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	_, _, err := p.producer.SendMessage(&sarama.ProducerMessage{
		Topic:   topic,
		Key:     sarama.ByteEncoder(msg.Key),
		Value:   sarama.ByteEncoder(msg.Value),
		Headers: msg.Headers,
	})
	return err
}

func (p *Producer) Close() error {
	if p == nil || p.producer == nil {
		return nil
	}
	return p.producer.Close()
}

// Handler 处理单条 Kafka 消息。
//
// 返回 nil 表示可以提交 offset；返回 error 表示不提交，Kafka 会重新投递。
// 业务失败但已经写入 DB 重试队列时，Handler 应返回 nil，避免阻塞分区。
type Handler interface {
	Handle(ctx context.Context, msg *sarama.ConsumerMessage) error
}

// Consumer 是 Kafka consumer group 的薄封装。
type Consumer struct {
	group   sarama.ConsumerGroup
	topic   string
	handler Handler
}

func NewConsumer(cfg Config, handler Handler) (*Consumer, error) {
	cfg = cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if handler == nil {
		return nil, errors.New("kafka handler is required")
	}

	sc := sarama.NewConfig()
	sc.Version = kafkaVersion
	sc.ClientID = cfg.ClientID
	sc.Consumer.Return.Errors = true
	sc.Consumer.Offsets.Initial = sarama.OffsetOldest
	sc.Consumer.Offsets.AutoCommit.Enable = true
	sc.Consumer.Offsets.AutoCommit.Interval = time.Second
	sc.Consumer.Group.Rebalance.GroupStrategies = []sarama.BalanceStrategy{sarama.NewBalanceStrategyRoundRobin()}
	sc.Consumer.Group.Session.Timeout = 30 * time.Second
	sc.Consumer.Group.Heartbeat.Interval = 3 * time.Second
	sc.Consumer.Group.Rebalance.Timeout = 60 * time.Second
	sc.Consumer.MaxProcessingTime = 30 * time.Second

	group, err := sarama.NewConsumerGroup(cfg.BrokerList(), cfg.ConsumerGroup, sc)
	if err != nil {
		return nil, err
	}
	return &Consumer{group: group, topic: cfg.Topic, handler: handler}, nil
}

func (c *Consumer) Start(ctx context.Context) error {
	errs := c.group.Errors()
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case err, ok := <-errs:
				if !ok {
					return
				}
				logx.Errorf("kafka consumer error: %v", err)
			}
		}
	}()

	for {
		if err := c.group.Consume(ctx, []string{c.topic}, c); err != nil && ctx.Err() == nil {
			logx.Errorf("kafka consumer group consume: %v", err)
		}
		if ctx.Err() != nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(3 * time.Second):
		}
	}
}

func (c *Consumer) Setup(sarama.ConsumerGroupSession) error {
	return nil
}

func (c *Consumer) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

func (c *Consumer) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for {
		select {
		case <-session.Context().Done():
			return nil
		case msg, ok := <-claim.Messages():
			if !ok {
				return nil
			}
			if err := c.handler.Handle(session.Context(), msg); err != nil {
				logx.Errorf("kafka handler topic=%s partition=%d offset=%d: %v",
					msg.Topic, msg.Partition, msg.Offset, err)
				return err
			}
			session.MarkMessage(msg, "")
		}
	}
}

func (c *Consumer) Close() error {
	if c == nil || c.group == nil {
		return nil
	}
	return c.group.Close()
}
