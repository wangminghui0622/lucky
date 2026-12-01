package gacha_play

import (
	"gorm.io/gorm"
)

var _ GachaOrdersModel = (*customGachaOrdersModel)(nil)

type (
	// GachaOrdersModel is an interface to be customized, add more methods here,
	// and implement the added methods in customGachaOrdersModel.
	GachaOrdersModel interface {
		gachaOrdersModel
		customGachaOrdersLogicModel
	}

	customGachaOrdersModel struct {
		*defaultGachaOrdersModel
	}

	customGachaOrdersLogicModel interface {
	}
)

// NewGachaOrdersModel returns a model for the database table.
func NewGachaOrdersModel(conn *gorm.DB) GachaOrdersModel {
	return &customGachaOrdersModel{
		defaultGachaOrdersModel: newGachaOrdersModel(conn),
	}
}
