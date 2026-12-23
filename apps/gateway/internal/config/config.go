package config

import (
	baseconfig "lucky/pkg/config"

	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	baseconfig.GatewayConfig
	JwtSecret                 string `json:",optional"`
	JwtExpireSeconds          int64  `json:",default=86400"`
	RefreshTokenExpireSeconds int64  `json:",default=2592000"`
	IdentityRpc               zrpc.RpcClientConf
	TradeRpc                  zrpc.RpcClientConf
	GachaRpc                  zrpc.RpcClientConf
	BaseRpc                   zrpc.RpcClientConf
	AssetsRpc                 zrpc.RpcClientConf
	MarketingRpc              zrpc.RpcClientConf
	TaskRpc                   zrpc.RpcClientConf
	OpsRpc                    zrpc.RpcClientConf
}
