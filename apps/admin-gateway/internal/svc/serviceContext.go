package svc

import (
	"lucky/apps/admin-gateway/internal/config"
	"lucky/apps/admin-gateway/internal/middleware"
	assetsclient "lucky/apps/assets/assetsClient"
	baseclient "lucky/apps/base/baseClient"
	catalogclient "lucky/apps/catalog/catalogClient"
	gachaclient "lucky/apps/gacha/gachaClient"
	matchpb "lucky/apps/gacha/match"
	identityclient "lucky/apps/identity/identityClient"
	marketingclient "lucky/apps/marketing/marketingClient"
	opsclient "lucky/apps/ops/opsClient"
	taskclient "lucky/apps/task/taskClient"
	tradeclient "lucky/apps/trade/tradeClient"
	"lucky/pkg/utils/cosx"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config           config.Config
	RequestId        rest.Middleware
	ConsoleAuth      rest.Middleware
	ConsoleAuthorize rest.Middleware
	IdentityRpc      identityclient.Identity
	AssetsRpc        assetsclient.Assets
	BaseRpc          baseclient.Base
	GachaRpc         gachaclient.GachaWithInfinite
	TradeRpc         tradeclient.Trade
	MatchRpc         matchpb.MatchClient
	OpsRpc           opsclient.Ops
	CatalogRpc       catalogclient.Catalog
	MarketingRpc     marketingclient.Marketing
	TaskRpc          taskclient.Task
	ObjectStorage    cosx.Storage
}

func NewServiceContext(c config.Config) *ServiceContext {
	interceptor := zrpc.WithUnaryClientInterceptor(tenantctx.UnaryClientInterceptor())
	gachaRpc := zrpc.MustNewClient(c.GachaRpc, interceptor)
	auth := middleware.NewConsoleAuthMiddleware(c.AdminToken, c.Console.PublicKeyBase64, c.Console.Issuer, c.Console.Audience)
	storage, err := cosx.New(cosx.ConfigFromEnv())
	if err != nil {
		panic(err)
	}
	return &ServiceContext{
		Config:           c,
		RequestId:        middleware.NewRequestIdMiddleware().Handle,
		ConsoleAuth:      auth.Handle,
		ConsoleAuthorize: middleware.NewConsoleAuthorizeMiddleware(auth).Handle,
		IdentityRpc:      identityclient.NewIdentity(zrpc.MustNewClient(c.IdentityRpc, interceptor)),
		AssetsRpc:        assetsclient.NewAssets(zrpc.MustNewClient(c.AssetsRpc, interceptor)),
		BaseRpc:          baseclient.NewBase(zrpc.MustNewClient(c.BaseRpc, interceptor)),
		GachaRpc:         gachaclient.NewGachaWithInfinite(gachaRpc),
		TradeRpc:         tradeclient.NewTrade(zrpc.MustNewClient(c.TradeRpc, interceptor)),
		MatchRpc:         matchpb.NewMatchClient(gachaRpc.Conn()),
		OpsRpc:           opsclient.NewOps(zrpc.MustNewClient(c.OpsRpc)),
		CatalogRpc:       catalogclient.NewCatalog(zrpc.MustNewClient(c.CatalogRpc, interceptor)),
		MarketingRpc:     marketingclient.NewMarketing(zrpc.MustNewClient(c.MarketingRpc, interceptor)),
		TaskRpc:          taskclient.NewTask(zrpc.MustNewClient(c.TaskRpc, interceptor)),
		ObjectStorage:    storage,
	}
}
