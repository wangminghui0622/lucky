package svc

import (
	"lucky/apps/assets/assetsClient"
	"lucky/apps/marketing/internal/config"
	"lucky/apps/marketing/internal/store"
	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/zrpc"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config     config.Config
	DB         *gorm.DB
	Content    *store.ContentStore
	QuoteState *store.QuoteStateStore
	Assets     assetsClient.Assets
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := dbx.Open(c.MySQL)
	if err != nil {
		panic(err)
	}
	return &ServiceContext{
		Config:     c,
		DB:         db,
		Content:    store.NewContentStore(db),
		QuoteState: store.NewQuoteStateStore(db),
		Assets:     assetsClient.NewAssets(zrpc.MustNewClient(c.AssetsRpc, zrpc.WithUnaryClientInterceptor(tenantctx.UnaryClientInterceptor()))),
	}
}
