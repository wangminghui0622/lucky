package svc

import (
	"lucky/apps/assets/assetsClient"
	"lucky/apps/gacha/gachaClient"
	"lucky/apps/gateway/internal/config"
	"lucky/apps/gateway/internal/middleware"
	"lucky/apps/identity/identityClient"
	"lucky/apps/trade/tradeClient"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config  config.Config
	JwtAuth rest.Middleware

	IdentityRpc identityClient.Identity
	TradeRpc    tradeClient.Trade
	GachaRpc    gachaClient.Gacha
	AssetsRpc   assetsClient.Assets
}

func NewServiceContext(c config.Config) *ServiceContext {
	interceptor := zrpc.WithUnaryClientInterceptor(tenantctx.UnaryClientInterceptor())
	return &ServiceContext{
		Config:      c,
		JwtAuth:     middleware.NewJwtAuthMiddleware(c.JwtSecret).Handle,
		IdentityRpc: identityClient.NewIdentity(zrpc.MustNewClient(c.IdentityRpc, interceptor)),
		TradeRpc:    tradeClient.NewTrade(zrpc.MustNewClient(c.TradeRpc, interceptor)),
		GachaRpc:    gachaClient.NewGacha(zrpc.MustNewClient(c.GachaRpc, interceptor)),
		AssetsRpc:   assetsClient.NewAssets(zrpc.MustNewClient(c.AssetsRpc, interceptor)),
	}
}
