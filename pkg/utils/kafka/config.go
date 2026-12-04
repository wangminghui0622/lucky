package kafka

import (
	"errors"
	"strconv"
	"strings"
)

// Bool 兼容 YAML 里的 "true"/"false" 和空字符串。
// 空字符串按 false 处理，方便 KAFKA_ENABLED 未设置时直接启动。
type Bool bool

func (b *Bool) UnmarshalText(text []byte) error {
	value := strings.TrimSpace(string(text))
	if value == "" {
		*b = false
		return nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return err
	}
	*b = Bool(parsed)
	return nil
}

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
	Enabled           Bool
	Brokers           Brokers
	Topic             string
	DLQTopic          string
	ConsumerGroup     string
	ClientID          string
	Partitions        int32
	ReplicationFactor int16
}

func (c Config) IsEnabled() bool {
	return bool(c.Enabled)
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

// Validate 校验启用 Kafka 时的必填项。
func (c Config) Validate() error {
	if !c.IsEnabled() {
		return nil
	}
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
