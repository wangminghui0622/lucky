// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package main

import (
	"flag"
	"fmt"

	"lucky/apps/admin-gateway/internal/config"
	"lucky/apps/admin-gateway/internal/handler"
	"lucky/apps/admin-gateway/internal/svc"
	"lucky/pkg/utils/httperr"
	"lucky/pkg/utils/validator"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

var configFile = flag.String("f", "pkg/etcs/admin-gateway-api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c, conf.UseEnv())
	httpx.SetValidator(validator.New())
	httpx.SetErrorHandlerCtx(httperr.Handle)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
