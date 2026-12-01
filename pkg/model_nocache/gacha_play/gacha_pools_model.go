package gacha_play

import (
	"gorm.io/gorm"
)

var _ GachaPoolsModel = (*customGachaPoolsModel)(nil)

type (
	// GachaPoolsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customGachaPoolsModel.
	GachaPoolsModel interface {
		gachaPoolsModel
		customGachaPoolsLogicModel
	}

	customGachaPoolsModel struct {
		*defaultGachaPoolsModel
	}

	customGachaPoolsLogicModel interface {
	}
)

// NewGachaPoolsModel returns a model for the database table.
func NewGachaPoolsModel(conn *gorm.DB) GachaPoolsModel {
	return &customGachaPoolsModel{
		defaultGachaPoolsModel: newGachaPoolsModel(conn),
	}
}
