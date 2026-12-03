package config

import (
	"testing"

	"github.com/zeromicro/go-zero/core/conf"
)

func TestLoadGatewayConfig(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("ETCD_ENDPOINTS", "127.0.0.1:2379")
	var c Config
	if err := conf.Load("../../../../pkg/etcs/gateway-api.yaml", &c, conf.UseEnv()); err != nil {
		t.Fatal(err)
	}
	if c.Timeout != 60000 {
		t.Fatalf("rest timeout = %d, want 60000", c.Timeout)
	}
	if c.TradeRpc.Timeout != 60000 {
		t.Fatalf("trade timeout = %d, want 60000", c.TradeRpc.Timeout)
	}
}
