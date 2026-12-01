package gacha_play

import (
	"gorm.io/gorm"
)

var _ GachaPrizesModel = (*customGachaPrizesModel)(nil)

type (
	// GachaPrizesModel is an interface to be customized, add more methods here,
	// and implement the added methods in customGachaPrizesModel.
	GachaPrizesModel interface {
		gachaPrizesModel
		customGachaPrizesLogicModel
	}

	customGachaPrizesModel struct {
		*defaultGachaPrizesModel
	}

	customGachaPrizesLogicModel interface {
	}
)

// NewGachaPrizesModel returns a model for the database table.
func NewGachaPrizesModel(conn *gorm.DB) GachaPrizesModel {
	return &customGachaPrizesModel{
		defaultGachaPrizesModel: newGachaPrizesModel(conn),
	}
}
