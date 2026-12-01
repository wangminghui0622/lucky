package config

import (
	baseconfig "lucky/pkg/config"

	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	baseconfig.RPCConfig
	GachaRpc  zrpc.RpcClientConf `json:"GachaRpc,optional"`
	AssetsRpc zrpc.RpcClientConf `json:"AssetsRpc,optional"`
	BaseRpc   zrpc.RpcClientConf `json:"BaseRpc,optional"`
}
