package kafka

import (
	"errors"
	"strings"
)

// Brokers 支持逗号分隔字符串，例如 "127.0.0.1:9092,127.0.0.1:9093"。
type Brokers []string

func (b *Brokers) UnmarshalText(text []byte) error {
	parts := strings.Split(string(text), ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	*b = out
	return nil
}

// Config 是 gacha-rpc 使用 Kafka 的配置。
type Config struct {
	Brokers           Brokers `json:",optional"`
	Topic             string  `json:",optional"`
	DLQTopic          string  `json:",optional"`
	ConsumerGroup     string  `json:",optional"`
	ClientID          string  `json:",optional"`
	Partitions        int32   `json:",optional"`
	ReplicationFactor int16   `json:",optional"`
}

// BrokerList 返回 Sarama 需要的 broker 切片。
func (c Config) BrokerList() []string {
	return []string(c.Brokers)
}

// Normalize 填充默认值；只修改副本，不影响调用方。
func (c Config) Normalize() Config {
	if c.Topic == "" {
		c.Topic = "gacha.outbox"
	}
	if c.DLQTopic == "" {
		c.DLQTopic = c.Topic + ".dlq"
	}
	if c.ConsumerGroup == "" {
		c.ConsumerGroup = "gacha-outbox-worker"
	}
	if c.ClientID == "" {
		c.ClientID = "lucky-gacha"
	}
	if c.Partitions <= 0 {
		c.Partitions = 6
	}
	if c.ReplicationFactor <= 0 {
		c.ReplicationFactor = 1
	}
	return c
}

// Validate 校验 Kafka 必填项。
func (c Config) Validate() error {
	if len(c.BrokerList()) == 0 {
		return errors.New("kafka brokers are required")
	}
	if strings.TrimSpace(c.Topic) == "" {
		return errors.New("kafka topic is required")
	}
	if strings.TrimSpace(c.ConsumerGroup) == "" {
		return errors.New("kafka consumer group is required")
	}
	return nil
}
