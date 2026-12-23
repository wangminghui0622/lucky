package config

import (
	"time"

	baseconfig "lucky/pkg/config"

	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	baseconfig.RPCConfig
	IntegrationRpc   zrpc.RpcClientConf `json:",optional"`
	JwtSecret        string             `json:",optional"`
	JwtExpireSeconds int64              `json:",default=86400"`
	// PhoneLoginDevCode 本地开发手机号验证码；为空则关闭开发手机号登录。
	PhoneLoginDevCode string `json:",optional"`
	// PhoneEncKey/PhoneIndexKey 为可选 32 字节或 base64 密钥；为空时从 JwtSecret 派生。
	PhoneEncKey       string `json:",optional"`
	PhoneIndexKey     string `json:",optional"`
	PhoneKeyID        string `json:",default=lucky-v1"`
	PhoneIndexVersion uint16 `json:",default=1"`
}

func (c Config) JwtExpire() time.Duration {
	if c.JwtExpireSeconds <= 0 {
		return 24 * time.Hour
	}
	return time.Duration(c.JwtExpireSeconds) * time.Second
}
