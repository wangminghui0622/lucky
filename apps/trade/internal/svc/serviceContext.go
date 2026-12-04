package svc

import (
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	assetsclient "lucky/apps/assets/assetsClient"
	baseclient "lucky/apps/base/baseClient"
	gachaclient "lucky/apps/gacha/gachaClient"
	"lucky/apps/trade/internal/config"
	"lucky/apps/trade/internal/store"
	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/redisx"

	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config config.Config
	DB     *gorm.DB
	Redis  *redis.Client
	Store  *store.Store
	Gacha  gachaclient.GachaWithInfinite
	Assets assetsclient.Assets
	Base   baseclient.Base
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := dbx.Open(c.MySQL)
	if err != nil {
		panic(err)
	}
	rdb, err := redisx.New(c.BizRedis)
	if err != nil {
		panic(err)
	}
	return &ServiceContext{
		Config: c,
		DB:     db,
		Redis:  rdb,
		Store:  store.New(db),
		Gacha:  gachaclient.NewGachaWithInfinite(zrpc.MustNewClient(c.GachaRpc)),
		Assets: assetsclient.NewAssets(zrpc.MustNewClient(c.AssetsRpc)),
		Base:   baseclient.NewBase(zrpc.MustNewClient(c.BaseRpc)),
	}
}
