// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package main

import (
	"flag"
	"fmt"

	"lucky/apps/gateway/internal/config"
	"lucky/apps/gateway/internal/handler"
	"lucky/apps/gateway/internal/httperr"
	"lucky/apps/gateway/internal/middleware"
	"lucky/apps/gateway/internal/svc"
	"lucky/pkg/utils/httpcors"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

var configFile = flag.String("f", "pkg/etcs/gateway-api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c, conf.UseEnv())
	httpx.SetErrorHandlerCtx(httperr.Handle)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)
	server.Use(httpcors.Middleware)
	server.Use(middleware.TenantMiddleware)
	handler.RegisterHandlers(server, ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
