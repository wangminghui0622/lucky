package config

import (
	"lucky/pkg/config"
	"lucky/pkg/utils/kafka"

	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	config.RPCConfig
	AssetsRpc    zrpc.RpcClientConf
	MarketingRpc zrpc.RpcClientConf
	Kafka        kafka.Config
}
