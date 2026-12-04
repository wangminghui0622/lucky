package config

import (
	"testing"

	"github.com/zeromicro/go-zero/core/conf"
)

func TestLoadAssetsKafkaConfig(t *testing.T) {
	t.Setenv("ETCD_ENDPOINTS", "127.0.0.1:2379")
	t.Setenv("MYSQL_HOST", "127.0.0.1")
	t.Setenv("MYSQL_PORT", "3306")
	t.Setenv("MYSQL_USER", "root")
	t.Setenv("MYSQL_PASSWORD", "root")
	t.Setenv("REDIS_HOST", "127.0.0.1")
	t.Setenv("REDIS_PORT", "6379")
	t.Setenv("REDIS_PASSWORD", "")
	t.Setenv("KAFKA_BROKERS", "127.0.0.1:29092")

	var cfg Config
	conf.MustLoad("../../../../pkg/etcs/assets-rpc.yaml", &cfg, conf.UseEnv())
	if got := cfg.Kafka.BrokerList(); len(got) != 1 || got[0] != "127.0.0.1:29092" {
		t.Fatalf("brokers = %#v", got)
	}
	if cfg.Kafka.Topic != "assets.outbox" {
		t.Fatalf("topic = %q", cfg.Kafka.Topic)
	}
}
