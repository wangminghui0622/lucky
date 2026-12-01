package svc

import (
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	assetsclient "lucky/apps/assets/assetsClient"
	"lucky/apps/gacha/internal/config"
	"lucky/apps/gacha/internal/store"
	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/redisx"

	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config config.Config
	DB     *gorm.DB
	Redis  *redis.Client
	Store  *store.Store
	Assets assetsclient.Assets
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
		Assets: assetsclient.NewAssets(zrpc.MustNewClient(c.AssetsRpc)),
	}
}
