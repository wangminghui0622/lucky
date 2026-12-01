package svc

import (
	"lucky/apps/marketing/internal/config"
	"lucky/apps/marketing/internal/store"
	"lucky/pkg/utils/dbx"

	"gorm.io/gorm"
)

type ServiceContext struct {
	Config  config.Config
	DB      *gorm.DB
	Content *store.ContentStore
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := dbx.Open(c.MySQL)
	if err != nil {
		panic(err)
	}
	return &ServiceContext{Config: c, DB: db, Content: store.NewContentStore(db)}
}
