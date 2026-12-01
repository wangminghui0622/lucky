package svc

import (
	"lucky/apps/admin-gateway/internal/config"
	"lucky/apps/admin-gateway/internal/middleware"
	gachaclient "lucky/apps/gacha/gachaClient"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config           config.Config
	RequestId        rest.Middleware
	ConsoleAuth      rest.Middleware
	ConsoleAuthorize rest.Middleware
	GachaRpc         gachaclient.Gacha
}

func NewServiceContext(c config.Config) *ServiceContext {
	interceptor := zrpc.WithUnaryClientInterceptor(tenantctx.UnaryClientInterceptor())
	return &ServiceContext{
		Config:           c,
		RequestId:        middleware.NewRequestIdMiddleware().Handle,
		ConsoleAuth:      middleware.NewConsoleAuthMiddleware(c.AdminToken).Handle,
		ConsoleAuthorize: middleware.NewConsoleAuthorizeMiddleware().Handle,
		GachaRpc:         gachaclient.NewGacha(zrpc.MustNewClient(c.GachaRpc, interceptor)),
	}
}
