// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"github.com/zeromicro/go-zero/rest"
	"lucky/apps/gateway/internal/config"
	"lucky/apps/gateway/internal/middleware"
)

type ServiceContext struct {
	Config  config.Config
	JwtAuth rest.Middleware
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:  c,
		JwtAuth: middleware.NewJwtAuthMiddleware().Handle,
	}
}
