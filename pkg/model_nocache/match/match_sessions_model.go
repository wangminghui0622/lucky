package match

import (
	"gorm.io/gorm"
)

var _ MatchSessionsModel = (*customMatchSessionsModel)(nil)

type (
	// MatchSessionsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customMatchSessionsModel.
	MatchSessionsModel interface {
		matchSessionsModel
		customMatchSessionsLogicModel
	}

	customMatchSessionsModel struct {
		*defaultMatchSessionsModel
	}

	customMatchSessionsLogicModel interface {
	}
)

// NewMatchSessionsModel returns a model for the database table.
func NewMatchSessionsModel(conn *gorm.DB) MatchSessionsModel {
	return &customMatchSessionsModel{
		defaultMatchSessionsModel: newMatchSessionsModel(conn),
	}
}
