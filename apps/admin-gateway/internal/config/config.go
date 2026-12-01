package config

import (
	baseconfig "lucky/pkg/config"

	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	baseconfig.GatewayConfig
	AdminToken string `json:",default=dev-admin-token"`
	GachaRpc   zrpc.RpcClientConf
}
