package config

import (
	"time"

	baseconfig "lucky/pkg/config"
)

type Config struct {
	baseconfig.RPCConfig
	JwtSecret        string `json:",default=lucky-dev-secret"`
	JwtExpireSeconds int64  `json:",default=86400"`
	// PhoneLoginDevCode 本地开发手机号验证码；为空则关闭开发手机号登录。
	PhoneLoginDevCode string `json:",optional"`
}

func (c Config) JwtExpire() time.Duration {
	if c.JwtExpireSeconds <= 0 {
		return 24 * time.Hour
	}
	return time.Duration(c.JwtExpireSeconds) * time.Second
}
