package gacha_play

import (
	"gorm.io/gorm"
)

var _ GachaParticipationsModel = (*customGachaParticipationsModel)(nil)

type (
	// GachaParticipationsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customGachaParticipationsModel.
	GachaParticipationsModel interface {
		gachaParticipationsModel
		customGachaParticipationsLogicModel
	}

	customGachaParticipationsModel struct {
		*defaultGachaParticipationsModel
	}

	customGachaParticipationsLogicModel interface {
	}
)

// NewGachaParticipationsModel returns a model for the database table.
func NewGachaParticipationsModel(conn *gorm.DB) GachaParticipationsModel {
	return &customGachaParticipationsModel{
		defaultGachaParticipationsModel: newGachaParticipationsModel(conn),
	}
}
