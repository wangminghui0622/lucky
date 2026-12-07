package config

import (
	baseconfig "lucky/pkg/config"
	"lucky/pkg/utils/kafka"

	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	baseconfig.RPCConfig
	GachaRpc     zrpc.RpcClientConf `json:"GachaRpc,optional"`
	AssetsRpc    zrpc.RpcClientConf `json:"AssetsRpc,optional"`
	BaseRpc      zrpc.RpcClientConf `json:"BaseRpc,optional"`
	MarketingRpc zrpc.RpcClientConf `json:"MarketingRpc,optional"`
	Kafka        kafka.Config       `json:"Kafka,optional"`
}
