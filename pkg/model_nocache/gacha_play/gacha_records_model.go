package gacha_play

import (
	"gorm.io/gorm"
)

var _ GachaRecordsModel = (*customGachaRecordsModel)(nil)

type (
	// GachaRecordsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customGachaRecordsModel.
	GachaRecordsModel interface {
		gachaRecordsModel
		customGachaRecordsLogicModel
	}

	customGachaRecordsModel struct {
		*defaultGachaRecordsModel
	}

	customGachaRecordsLogicModel interface {
	}
)

// NewGachaRecordsModel returns a model for the database table.
func NewGachaRecordsModel(conn *gorm.DB) GachaRecordsModel {
	return &customGachaRecordsModel{
		defaultGachaRecordsModel: newGachaRecordsModel(conn),
	}
}
