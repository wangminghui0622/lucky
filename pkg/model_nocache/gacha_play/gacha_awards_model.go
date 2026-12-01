package gacha_play

import (
	"gorm.io/gorm"
)

var _ GachaAwardsModel = (*customGachaAwardsModel)(nil)

type (
	// GachaAwardsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customGachaAwardsModel.
	GachaAwardsModel interface {
		gachaAwardsModel
		customGachaAwardsLogicModel
	}

	customGachaAwardsModel struct {
		*defaultGachaAwardsModel
	}

	customGachaAwardsLogicModel interface {
	}
)

// NewGachaAwardsModel returns a model for the database table.
func NewGachaAwardsModel(conn *gorm.DB) GachaAwardsModel {
	return &customGachaAwardsModel{
		defaultGachaAwardsModel: newGachaAwardsModel(conn),
	}
}
