package config

import (
	baseconfig "lucky/pkg/config"

	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	baseconfig.GatewayConfig
	AdminToken   string `json:",default=dev-admin-token"`
	IdentityRpc  zrpc.RpcClientConf
	BaseRpc      zrpc.RpcClientConf
	GachaRpc     zrpc.RpcClientConf
	OpsRpc       zrpc.RpcClientConf
	CatalogRpc   zrpc.RpcClientConf
	MarketingRpc zrpc.RpcClientConf
	TaskRpc      zrpc.RpcClientConf
	Console      ConsoleConf
}

// ConsoleConf 控制台 JWT 本地验签配置；公钥与 ops-rpc 的 Console.PrivateKeyBase64 配对。
type ConsoleConf struct {
	PublicKeyBase64 string `json:",optional"`
	Issuer          string `json:",default=luckybox-console"`
	Audience        string `json:",default=console-api"`
}
