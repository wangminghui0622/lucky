package config

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/zeromicro/go-zero/core/conf"
)

func TestEtcsConfigsLoad(t *testing.T) {
	t.Setenv("MYSQL_HOST", "127.0.0.1")
	t.Setenv("MYSQL_PORT", "3306")
	t.Setenv("MYSQL_USER", "root")
	t.Setenv("MYSQL_PASSWORD", "test")
	t.Setenv("REDIS_HOST", "127.0.0.1")
	t.Setenv("REDIS_PORT", "6379")
	t.Setenv("REDIS_PASSWORD", "")
	t.Setenv("ETCD_ENDPOINTS", "127.0.0.1:2379")
	t.Setenv("ADMIN_TOKEN", "test-admin")

	files, err := filepath.Glob("../etcs/*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no etcs configs found")
	}

	for _, file := range files {
		name := filepath.Base(file)
		switch {
		case strings.Contains(name, "gateway"):
			var c GatewayConfig
			if err := conf.Load(file, &c, conf.UseEnv()); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if c.Name == "" || c.Port == 0 {
				t.Fatalf("%s: missing gateway fields: %+v", name, c)
			}
		default:
			var c RPCConfig
			if err := conf.Load(file, &c, conf.UseEnv()); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if c.Name == "" || c.ListenOn == "" {
				t.Fatalf("%s: missing rpc fields: %+v", name, c)
			}
			if c.MySQL.DataSource == "" {
				t.Fatalf("%s: missing MySQL.DataSource", name)
			}
			if c.BizRedis.Addr == "" {
				t.Fatalf("%s: missing BizRedis.Addr", name)
			}
		}
	}
}
