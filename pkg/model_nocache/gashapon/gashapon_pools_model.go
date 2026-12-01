package gashapon

import (
	"gorm.io/gorm"
)

var _ GashaponPoolsModel = (*customGashaponPoolsModel)(nil)

type (
	// GashaponPoolsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customGashaponPoolsModel.
	GashaponPoolsModel interface {
		gashaponPoolsModel
		customGashaponPoolsLogicModel
	}

	customGashaponPoolsModel struct {
		*defaultGashaponPoolsModel
	}

	customGashaponPoolsLogicModel interface {
	}
)

// NewGashaponPoolsModel returns a model for the database table.
func NewGashaponPoolsModel(conn *gorm.DB) GashaponPoolsModel {
	return &customGashaponPoolsModel{
		defaultGashaponPoolsModel: newGashaponPoolsModel(conn),
	}
}
