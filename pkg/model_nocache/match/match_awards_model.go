package match

import (
	"gorm.io/gorm"
)

var _ MatchAwardsModel = (*customMatchAwardsModel)(nil)

type (
	// MatchAwardsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customMatchAwardsModel.
	MatchAwardsModel interface {
		matchAwardsModel
		customMatchAwardsLogicModel
	}

	customMatchAwardsModel struct {
		*defaultMatchAwardsModel
	}

	customMatchAwardsLogicModel interface {
	}
)

// NewMatchAwardsModel returns a model for the database table.
func NewMatchAwardsModel(conn *gorm.DB) MatchAwardsModel {
	return &customMatchAwardsModel{
		defaultMatchAwardsModel: newMatchAwardsModel(conn),
	}
}
