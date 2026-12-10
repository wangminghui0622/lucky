package main

import (
	"flag"
	"fmt"

	"lucky/apps/gacha/gacha"
	infinitepb "lucky/apps/gacha/infinite"
	"lucky/apps/gacha/internal/config"
	"lucky/apps/gacha/internal/infinite"
	"lucky/apps/gacha/internal/match"
	"lucky/apps/gacha/internal/modes"
	"lucky/apps/gacha/internal/server"
	"lucky/apps/gacha/internal/svc"
	"lucky/apps/gacha/internal/worker"
	matchpb "lucky/apps/gacha/match"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "pkg/etcs/gacha-rpc.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c, conf.UseEnv())
	modes.Register()
	ctx := svc.NewServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		gacha.RegisterGachaServer(grpcServer, server.NewGachaServer(ctx))
		infinitepb.RegisterInfiniteServer(grpcServer, infinite.NewServer(ctx.DB))
		matchpb.RegisterMatchServer(grpcServer, match.NewServer(ctx.DB))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()
	s.AddUnaryInterceptors(tenantctx.UnaryServerInterceptor())
	worker.Start(ctx)

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
