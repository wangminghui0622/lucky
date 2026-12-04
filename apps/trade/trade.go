package main

import (
	"flag"
	"fmt"

	"lucky/apps/trade/internal/config"
	"lucky/apps/trade/internal/server"
	"lucky/apps/trade/internal/svc"
	"lucky/apps/trade/internal/worker"
	"lucky/apps/trade/trade"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "pkg/etcs/trade-rpc.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c, conf.UseEnv())
	ctx := svc.NewServiceContext(c)
	stopWorker, err := worker.Start(ctx)
	if err != nil {
		panic(err)
	}
	defer stopWorker()

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		trade.RegisterTradeServer(grpcServer, server.NewTradeServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()
	s.AddUnaryInterceptors(tenantctx.UnaryServerInterceptor())

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
