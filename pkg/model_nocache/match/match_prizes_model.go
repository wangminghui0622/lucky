package match

import (
	"gorm.io/gorm"
)

var _ MatchPrizesModel = (*customMatchPrizesModel)(nil)

type (
	// MatchPrizesModel is an interface to be customized, add more methods here,
	// and implement the added methods in customMatchPrizesModel.
	MatchPrizesModel interface {
		matchPrizesModel
		customMatchPrizesLogicModel
	}

	customMatchPrizesModel struct {
		*defaultMatchPrizesModel
	}

	customMatchPrizesLogicModel interface {
	}
)

// NewMatchPrizesModel returns a model for the database table.
func NewMatchPrizesModel(conn *gorm.DB) MatchPrizesModel {
	return &customMatchPrizesModel{
		defaultMatchPrizesModel: newMatchPrizesModel(conn),
	}
}
