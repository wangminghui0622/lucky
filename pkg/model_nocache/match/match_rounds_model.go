package match

import (
	"gorm.io/gorm"
)

var _ MatchRoundsModel = (*customMatchRoundsModel)(nil)

type (
	// MatchRoundsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customMatchRoundsModel.
	MatchRoundsModel interface {
		matchRoundsModel
		customMatchRoundsLogicModel
	}

	customMatchRoundsModel struct {
		*defaultMatchRoundsModel
	}

	customMatchRoundsLogicModel interface {
	}
)

// NewMatchRoundsModel returns a model for the database table.
func NewMatchRoundsModel(conn *gorm.DB) MatchRoundsModel {
	return &customMatchRoundsModel{
		defaultMatchRoundsModel: newMatchRoundsModel(conn),
	}
}
