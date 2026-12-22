package svc

import (
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	assetsclient "lucky/apps/assets/assetsClient"
	baseclient "lucky/apps/base/baseClient"
	gachaclient "lucky/apps/gacha/gachaClient"
	marketingclient "lucky/apps/marketing/marketingClient"
	"lucky/apps/trade/internal/config"
	"lucky/apps/trade/internal/store"
	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/redisx"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config    config.Config
	DB        *gorm.DB
	Redis     *redis.Client
	Store     *store.Store
	Gacha     gachaclient.GachaWithInfinite
	Assets    assetsclient.Assets
	Base      baseclient.Base
	Marketing marketingclient.Marketing
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := dbx.Open(c.MySQL)
	if err != nil {
		panic(err)
	}
	rdb, err := redisx.New(c.BizRedis)
	if err != nil {
		panic(err)
	}
	interceptor := zrpc.WithUnaryClientInterceptor(tenantctx.UnaryClientInterceptor())
	return &ServiceContext{
		Config:    c,
		DB:        db,
		Redis:     rdb,
		Store:     store.New(db),
		Gacha:     gachaclient.NewGachaWithInfinite(zrpc.MustNewClient(c.GachaRpc, interceptor)),
		Assets:    assetsclient.NewAssets(zrpc.MustNewClient(c.AssetsRpc, interceptor)),
		Base:      baseclient.NewBase(zrpc.MustNewClient(c.BaseRpc, interceptor)),
		Marketing: marketingclient.NewMarketing(zrpc.MustNewClient(c.MarketingRpc, interceptor)),
	}
}
