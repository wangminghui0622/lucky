package main

import (
	"flag"
	"fmt"

	"lucky/apps/assets/assets"
	"lucky/apps/assets/internal/config"
	"lucky/apps/assets/internal/server"
	"lucky/apps/assets/internal/svc"
	"lucky/apps/assets/internal/worker"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "pkg/etcs/assets-rpc.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c, conf.UseEnv())
	c.Payment = config.ApplyPaymentEnv(c.Payment)
	ctx := svc.NewServiceContext(c)
	stopWorker, err := worker.Start(ctx)
	if err != nil {
		panic(err)
	}
	defer stopWorker()

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		assets.RegisterAssetsServer(grpcServer, server.NewAssetsServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()
	s.AddUnaryInterceptors(tenantctx.UnaryServerInterceptor())

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
