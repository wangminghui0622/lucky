package gacha_play

import (
	"gorm.io/gorm"
)

var _ GachaSequencesModel = (*customGachaSequencesModel)(nil)

type (
	// GachaSequencesModel is an interface to be customized, add more methods here,
	// and implement the added methods in customGachaSequencesModel.
	GachaSequencesModel interface {
		gachaSequencesModel
		customGachaSequencesLogicModel
	}

	customGachaSequencesModel struct {
		*defaultGachaSequencesModel
	}

	customGachaSequencesLogicModel interface {
	}
)

// NewGachaSequencesModel returns a model for the database table.
func NewGachaSequencesModel(conn *gorm.DB) GachaSequencesModel {
	return &customGachaSequencesModel{
		defaultGachaSequencesModel: newGachaSequencesModel(conn),
	}
}
