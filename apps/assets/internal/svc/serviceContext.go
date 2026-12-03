package svc

import (
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"lucky/apps/assets/internal/config"
	"lucky/apps/assets/internal/payment"
	"lucky/apps/assets/internal/store"
	"lucky/pkg/utils/dbx"
	"lucky/pkg/utils/redisx"
)

type ServiceContext struct {
	Config           config.Config
	DB               *gorm.DB
	Redis            *redis.Client
	Store            *store.Store
	PaymentProviders map[int32]payment.Provider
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
		Config:           c,
		DB:               db,
		Redis:            rdb,
		Store:            store.New(db),
		PaymentProviders: payment.NewProviders(c.Payment),
	}
}
