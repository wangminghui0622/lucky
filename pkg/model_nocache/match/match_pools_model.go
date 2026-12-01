package match

import (
	"gorm.io/gorm"
)

var _ MatchPoolsModel = (*customMatchPoolsModel)(nil)

type (
	// MatchPoolsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customMatchPoolsModel.
	MatchPoolsModel interface {
		matchPoolsModel
		customMatchPoolsLogicModel
	}

	customMatchPoolsModel struct {
		*defaultMatchPoolsModel
	}

	customMatchPoolsLogicModel interface {
	}
)

// NewMatchPoolsModel returns a model for the database table.
func NewMatchPoolsModel(conn *gorm.DB) MatchPoolsModel {
	return &customMatchPoolsModel{
		defaultMatchPoolsModel: newMatchPoolsModel(conn),
	}
}
