package svc

import (
	"context"

	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"gorm.io/gorm"

	assetsclient "lucky/apps/assets/assetsClient"
	"lucky/apps/gacha/internal/config"
	"lucky/apps/gacha/internal/engine"
	"lucky/apps/gacha/internal/store"
	marketingclient "lucky/apps/marketing/marketingClient"
	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/gamekit"
	"lucky/pkg/utils/redisx"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/zrpc"
)

// MarketingClient 是 gacha 需要的营销服务能力子集。
type MarketingClient interface {
	GrantPlayCoupon(ctx context.Context, in *marketingclient.GrantPlayCouponReq,
		opts ...grpc.CallOption) (*marketingclient.GrantPlayCouponResp, error)
}

type ServiceContext struct {
	Config    config.Config
	DB        *gorm.DB
	Redis     *redis.Client
	Store     *store.Store
	Assets    assetsclient.Assets
	Marketing MarketingClient
	Games     *gamekit.Registry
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
	games := gamekit.NewRegistry()
	if err := engine.Register(games, db); err != nil {
		panic(err)
	}
	interceptor := zrpc.WithUnaryClientInterceptor(tenantctx.UnaryClientInterceptor())
	return &ServiceContext{
		Config:    c,
		DB:        db,
		Redis:     rdb,
		Store:     store.New(db),
		Assets:    assetsclient.NewAssets(zrpc.MustNewClient(c.AssetsRpc, interceptor)),
		Marketing: marketingclient.NewMarketing(zrpc.MustNewClient(c.MarketingRpc, interceptor)),
		Games:     games,
	}
}
