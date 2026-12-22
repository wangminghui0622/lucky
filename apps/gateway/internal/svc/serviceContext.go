package svc

import (
	"lucky/apps/assets/assetsClient"
	baseclient "lucky/apps/base/baseClient"
	"lucky/apps/gacha/gachaClient"
	matchpb "lucky/apps/gacha/match"
	"lucky/apps/gateway/internal/config"
	"lucky/apps/gateway/internal/middleware"
	"lucky/apps/identity/identityClient"
	marketingclient "lucky/apps/marketing/marketingClient"
	opsclient "lucky/apps/ops/opsClient"
	taskclient "lucky/apps/task/taskClient"
	"lucky/apps/trade/tradeClient"
	"lucky/pkg/utils/cosx"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config          config.Config
	JwtAuth         rest.Middleware
	OptionalJwtAuth rest.Middleware

	IdentityRpc   identityClient.Identity
	TradeRpc      tradeClient.Trade
	GachaRpc      gachaClient.GachaWithInfinite
	MatchRpc      matchpb.MatchClient
	AssetsRpc     assetsClient.Assets
	BaseRpc       baseclient.Base
	MarketingRpc  marketingclient.Marketing
	TaskRpc       taskclient.Task
	OpsRpc        opsclient.Ops
	ObjectStorage cosx.Storage
}

func NewServiceContext(c config.Config) *ServiceContext {
	if c.JwtSecret == "" {
		panic("JWT_SECRET is required")
	}
	interceptor := zrpc.WithUnaryClientInterceptor(tenantctx.UnaryClientInterceptor())
	gachaRpc := zrpc.MustNewClient(c.GachaRpc, interceptor)
	storage, err := cosx.New(cosx.ConfigFromEnv())
	if err != nil {
		panic(err)
	}
	return &ServiceContext{
		Config:          c,
		JwtAuth:         middleware.NewJwtAuthMiddleware(c.JwtSecret).Handle,
		OptionalJwtAuth: middleware.NewOptionalJwtAuthMiddleware(c.JwtSecret).Handle,
		IdentityRpc:     identityClient.NewIdentity(zrpc.MustNewClient(c.IdentityRpc, interceptor)),
		TradeRpc:        tradeClient.NewTrade(zrpc.MustNewClient(c.TradeRpc, interceptor)),
		GachaRpc:        gachaClient.NewGachaWithInfinite(gachaRpc),
		MatchRpc:        matchpb.NewMatchClient(gachaRpc.Conn()),
		AssetsRpc:       assetsClient.NewAssets(zrpc.MustNewClient(c.AssetsRpc, interceptor)),
		BaseRpc:         baseclient.NewBase(zrpc.MustNewClient(c.BaseRpc, interceptor)),
		MarketingRpc:    marketingclient.NewMarketing(zrpc.MustNewClient(c.MarketingRpc, interceptor)),
		TaskRpc:         taskclient.NewTask(zrpc.MustNewClient(c.TaskRpc, interceptor)),
		OpsRpc:          opsclient.NewOps(zrpc.MustNewClient(c.OpsRpc, interceptor)),
		ObjectStorage:   storage,
	}
}
