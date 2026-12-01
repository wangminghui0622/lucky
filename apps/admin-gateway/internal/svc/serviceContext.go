// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"github.com/zeromicro/go-zero/rest"
	"lucky/apps/admin-gateway/internal/config"
	"lucky/apps/admin-gateway/internal/middleware"
)

type ServiceContext struct {
	Config           config.Config
	RequestId        rest.Middleware
	ConsoleAuth      rest.Middleware
	ConsoleAuthorize rest.Middleware
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:           c,
		RequestId:        middleware.NewRequestIdMiddleware().Handle,
		ConsoleAuth:      middleware.NewConsoleAuthMiddleware().Handle,
		ConsoleAuthorize: middleware.NewConsoleAuthorizeMiddleware().Handle,
	}
}
