package match

import (
	"gorm.io/gorm"
)

var _ MatchChampionPayoutsModel = (*customMatchChampionPayoutsModel)(nil)

type (
	// MatchChampionPayoutsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customMatchChampionPayoutsModel.
	MatchChampionPayoutsModel interface {
		matchChampionPayoutsModel
		customMatchChampionPayoutsLogicModel
	}

	customMatchChampionPayoutsModel struct {
		*defaultMatchChampionPayoutsModel
	}

	customMatchChampionPayoutsLogicModel interface {
	}
)

// NewMatchChampionPayoutsModel returns a model for the database table.
func NewMatchChampionPayoutsModel(conn *gorm.DB) MatchChampionPayoutsModel {
	return &customMatchChampionPayoutsModel{
		defaultMatchChampionPayoutsModel: newMatchChampionPayoutsModel(conn),
	}
}
