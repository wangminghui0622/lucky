package config

import (
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"

	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/redisx"
)

// GatewayConfig 是 HTTP 网关配置；网关只调用 RPC，不直接连 MySQL/Redis。
type GatewayConfig struct {
	rest.RestConf
}

// RPCConfig 是 RPC 服务通用配置。
type RPCConfig struct {
	zrpc.RpcServerConf
	MySQL    dbx.Config    `json:"MySQL,optional"`
	BizRedis redisx.Config `json:"BizRedis,optional"`
}

// Config 保留网关配置别名。
type Config = GatewayConfig
