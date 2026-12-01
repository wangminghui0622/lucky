package svc

import (
	"lucky/apps/catalog/internal/config"
	"lucky/apps/catalog/internal/store"
	"lucky/pkg/utils/dbx"

	"gorm.io/gorm"
)

type ServiceContext struct {
	Config config.Config
	DB     *gorm.DB
	Store  *store.Store
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := dbx.Open(c.MySQL)
	if err != nil {
		panic(err)
	}
	return &ServiceContext{Config: c, DB: db, Store: store.New(db)}
}
