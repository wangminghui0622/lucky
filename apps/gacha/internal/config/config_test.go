package config

import (
	"testing"

	"github.com/zeromicro/go-zero/core/conf"
)

func loadTestConfig(t *testing.T, kafkaEnabled, kafkaBrokers string) Config {
	t.Helper()
	t.Setenv("ETCD_ENDPOINTS", "127.0.0.1:2379")
	t.Setenv("MYSQL_HOST", "127.0.0.1")
	t.Setenv("MYSQL_PORT", "3306")
	t.Setenv("MYSQL_USER", "root")
	t.Setenv("MYSQL_PASSWORD", "root")
	t.Setenv("REDIS_HOST", "127.0.0.1")
	t.Setenv("REDIS_PORT", "6379")
	t.Setenv("REDIS_PASSWORD", "")
	t.Setenv("KAFKA_ENABLED", kafkaEnabled)
	t.Setenv("KAFKA_BROKERS", kafkaBrokers)

	var cfg Config
	conf.MustLoad("../../../../pkg/etcs/gacha-rpc.yaml", &cfg, conf.UseEnv())
	return cfg
}

func TestLoadGachaKafkaConfig(t *testing.T) {
	cfg := loadTestConfig(t, "true", "127.0.0.1:29092")
	if !cfg.Kafka.IsEnabled() {
		t.Fatal("kafka should be enabled")
	}
	if got := cfg.Kafka.BrokerList(); len(got) != 1 || got[0] != "127.0.0.1:29092" {
		t.Fatalf("brokers = %#v", got)
	}
	if cfg.Kafka.Topic != "gacha.outbox" {
		t.Fatalf("topic = %q", cfg.Kafka.Topic)
	}
}

func TestLoadGachaKafkaConfigDisabled(t *testing.T) {
	cfg := loadTestConfig(t, "false", "127.0.0.1:29092")
	if cfg.Kafka.IsEnabled() {
		t.Fatal("kafka should be disabled")
	}
}

func TestLoadGachaKafkaConfigEmpty(t *testing.T) {
	cfg := loadTestConfig(t, "", "")
	if cfg.Kafka.IsEnabled() {
		t.Fatal("kafka should be disabled when env is empty")
	}
	if len(cfg.Kafka.BrokerList()) != 0 {
		t.Fatalf("brokers = %#v", cfg.Kafka.BrokerList())
	}
}
