package svc

import (
	"gorm.io/gorm"

	"lucky/apps/identity/internal/config"
	"lucky/apps/identity/internal/store"
	"lucky/pkg/utils/dbx"
)

type ServiceContext struct {
	Config config.Config
	DB     *gorm.DB
	Store  *store.Store
}

func NewServiceContext(c config.Config) *ServiceContext {
	if c.JwtSecret == "" {
		panic("JWT_SECRET is required")
	}
	db, err := dbx.Open(c.MySQL)
	if err != nil {
		panic(err)
	}
	return &ServiceContext{
		Config: c,
		DB:     db,
		Store:  store.New(db),
	}
}
