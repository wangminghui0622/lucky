package kafka

import (
	"reflect"
	"testing"
)

func TestBrokersUnmarshalText(t *testing.T) {
	var brokers Brokers
	if err := brokers.UnmarshalText([]byte("127.0.0.1:9092, 127.0.0.1:9093")); err != nil {
		t.Fatal(err)
	}
	want := Brokers{"127.0.0.1:9092", "127.0.0.1:9093"}
	if !reflect.DeepEqual(brokers, want) {
		t.Fatalf("got %#v, want %#v", brokers, want)
	}
}

func TestBrokersUnmarshalTextEmpty(t *testing.T) {
	var brokers Brokers
	if err := brokers.UnmarshalText([]byte(" , ")); err != nil {
		t.Fatal(err)
	}
	if len(brokers) != 0 {
		t.Fatalf("got %#v, want empty", brokers)
	}
}

func TestConfigNormalize(t *testing.T) {
	cfg := Config{Brokers: Brokers{"127.0.0.1:9092"}}.Normalize()
	if cfg.Topic != "gacha.outbox" {
		t.Fatalf("topic = %q", cfg.Topic)
	}
	if cfg.DLQTopic != "gacha.outbox.dlq" {
		t.Fatalf("dlq topic = %q", cfg.DLQTopic)
	}
	if cfg.ConsumerGroup != "gacha-outbox-worker" {
		t.Fatalf("consumer group = %q", cfg.ConsumerGroup)
	}
	if cfg.ClientID != "lucky-gacha" {
		t.Fatalf("client id = %q", cfg.ClientID)
	}
	if cfg.Partitions != 6 || cfg.ReplicationFactor != 1 {
		t.Fatalf("partitions=%d replication=%d", cfg.Partitions, cfg.ReplicationFactor)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestConfigValidateRequiresBrokers(t *testing.T) {
	if err := (Config{}).Normalize().Validate(); err == nil {
		t.Fatal("expected brokers required")
	}
}
