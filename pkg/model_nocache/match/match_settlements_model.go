package match

import (
	"gorm.io/gorm"
)

var _ MatchSettlementsModel = (*customMatchSettlementsModel)(nil)

type (
	// MatchSettlementsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customMatchSettlementsModel.
	MatchSettlementsModel interface {
		matchSettlementsModel
		customMatchSettlementsLogicModel
	}

	customMatchSettlementsModel struct {
		*defaultMatchSettlementsModel
	}

	customMatchSettlementsLogicModel interface {
	}
)

// NewMatchSettlementsModel returns a model for the database table.
func NewMatchSettlementsModel(conn *gorm.DB) MatchSettlementsModel {
	return &customMatchSettlementsModel{
		defaultMatchSettlementsModel: newMatchSettlementsModel(conn),
	}
}
