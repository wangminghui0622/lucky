package config

import (
	"testing"

	"github.com/zeromicro/go-zero/core/conf"
)

func TestApplyPaymentEnv(t *testing.T) {
	t.Setenv("PAYMENT_MOCK", "false")
	t.Setenv("ALIPAY_APP_ID", "2026000000000001")
	t.Setenv("ALIPAY_PRIVATE_KEY", "private-key")
	t.Setenv("ALIPAY_PUBLIC_KEY", "public-key")
	t.Setenv("ALIPAY_NOTIFY_URL", "https://example.com/gacha/api/v1/payment/callback/alipay")
	t.Setenv("ALIPAY_MODE", "wap")
	t.Setenv("ALIPAY_RETURN_URL", "https://example.com/return")
	t.Setenv("ALIPAY_QUIT_URL", "https://example.com/quit")

	cfg := ApplyPaymentEnv(PaymentConfig{Mock: true})
	if cfg.Mock {
		t.Fatal("PAYMENT_MOCK=false should disable mock mode")
	}
	if cfg.Alipay.AppId != "2026000000000001" || cfg.Alipay.PrivateKey != "private-key" ||
		cfg.Alipay.PublicKey != "public-key" || cfg.Alipay.Mode != "wap" ||
		cfg.Alipay.ReturnUrl != "https://example.com/return" || cfg.Alipay.QuitUrl != "https://example.com/quit" ||
		cfg.Alipay.NotifyUrl != "https://example.com/gacha/api/v1/payment/callback/alipay" {
		t.Fatalf("unexpected alipay env override: %+v", cfg.Alipay)
	}

	for _, key := range []string{
		"PAYMENT_MOCK", "ALIPAY_APP_ID", "ALIPAY_PRIVATE_KEY", "ALIPAY_PUBLIC_KEY",
		"ALIPAY_NOTIFY_URL", "ALIPAY_MODE", "ALIPAY_RETURN_URL", "ALIPAY_QUIT_URL",
	} {
		t.Setenv(key, "")
	}
	cfg = ApplyPaymentEnv(PaymentConfig{Mock: true, Alipay: AlipayConfig{AppId: "from-yaml"}})
	if !cfg.Mock || cfg.Alipay.AppId != "from-yaml" {
		t.Fatalf("empty env must keep yaml config: %+v", cfg)
	}
}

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
