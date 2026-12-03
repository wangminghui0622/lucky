package svc

import (
	"lucky/apps/base/internal/config"
	"lucky/pkg/utils/dbx"

	"gorm.io/gorm"
)

type ServiceContext struct {
	Config    config.Config
	DB        *gorm.DB
	Decisions *DecisionWriter
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := dbx.Open(c.MySQL)
	if err != nil {
		panic(err)
	}
	return &ServiceContext{Config: c, DB: db, Decisions: NewDecisionWriter(db)}
}
