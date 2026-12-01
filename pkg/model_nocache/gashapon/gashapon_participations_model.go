package gashapon

import (
	"gorm.io/gorm"
)

var _ GashaponParticipationsModel = (*customGashaponParticipationsModel)(nil)

type (
	// GashaponParticipationsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customGashaponParticipationsModel.
	GashaponParticipationsModel interface {
		gashaponParticipationsModel
		customGashaponParticipationsLogicModel
	}

	customGashaponParticipationsModel struct {
		*defaultGashaponParticipationsModel
	}

	customGashaponParticipationsLogicModel interface {
	}
)

// NewGashaponParticipationsModel returns a model for the database table.
func NewGashaponParticipationsModel(conn *gorm.DB) GashaponParticipationsModel {
	return &customGashaponParticipationsModel{
		defaultGashaponParticipationsModel: newGashaponParticipationsModel(conn),
	}
}
