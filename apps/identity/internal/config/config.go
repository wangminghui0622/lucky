package config

import (
	"time"

	baseconfig "lucky/pkg/config"
)

type Config struct {
	baseconfig.RPCConfig
	JwtSecret        string `json:",default=lucky-dev-secret"`
	JwtExpireSeconds int64  `json:",default=86400"`
}

func (c Config) JwtExpire() time.Duration {
	if c.JwtExpireSeconds <= 0 {
		return 24 * time.Hour
	}
	return time.Duration(c.JwtExpireSeconds) * time.Second
}
