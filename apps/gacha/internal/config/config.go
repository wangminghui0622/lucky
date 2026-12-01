package config

import (
	"lucky/pkg/config"

	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	config.RPCConfig
	AssetsRpc zrpc.RpcClientConf
}
