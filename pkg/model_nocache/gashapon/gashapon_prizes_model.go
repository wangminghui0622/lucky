package gashapon

import (
	"gorm.io/gorm"
)

var _ GashaponPrizesModel = (*customGashaponPrizesModel)(nil)

type (
	// GashaponPrizesModel is an interface to be customized, add more methods here,
	// and implement the added methods in customGashaponPrizesModel.
	GashaponPrizesModel interface {
		gashaponPrizesModel
		customGashaponPrizesLogicModel
	}

	customGashaponPrizesModel struct {
		*defaultGashaponPrizesModel
	}

	customGashaponPrizesLogicModel interface {
	}
)

// NewGashaponPrizesModel returns a model for the database table.
func NewGashaponPrizesModel(conn *gorm.DB) GashaponPrizesModel {
	return &customGashaponPrizesModel{
		defaultGashaponPrizesModel: newGashaponPrizesModel(conn),
	}
}
