package config

import (
	"github.com/zeromicro/go-zero/rest"

	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/redisx"
)

// Config 是服务通用配置骨架。
// 各服务在此基础上追加自己的字段。
type Config struct {
	rest.RestConf
	MySQL dbx.Config    `json:"MySQL"`
	Redis redisx.Config `json:"Redis"`
}
