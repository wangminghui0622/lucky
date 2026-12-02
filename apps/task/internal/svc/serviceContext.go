package svc

import (
	marketingclient "lucky/apps/marketing/marketingClient"
	"lucky/apps/task/internal/config"
	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/zrpc"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config       config.Config
	DB           *gorm.DB
	MarketingRpc marketingclient.Marketing
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := dbx.Open(c.MySQL)
	if err != nil {
		panic(err)
	}
	return &ServiceContext{
		Config:       c,
		DB:           db,
		MarketingRpc: marketingclient.NewMarketing(zrpc.MustNewClient(c.MarketingRpc, zrpc.WithUnaryClientInterceptor(tenantctx.UnaryClientInterceptor()))),
	}
}
