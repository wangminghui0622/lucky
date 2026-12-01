package gashapon

import (
	"gorm.io/gorm"
)

var _ GashaponOrdersModel = (*customGashaponOrdersModel)(nil)

type (
	// GashaponOrdersModel is an interface to be customized, add more methods here,
	// and implement the added methods in customGashaponOrdersModel.
	GashaponOrdersModel interface {
		gashaponOrdersModel
		customGashaponOrdersLogicModel
	}

	customGashaponOrdersModel struct {
		*defaultGashaponOrdersModel
	}

	customGashaponOrdersLogicModel interface {
	}
)

// NewGashaponOrdersModel returns a model for the database table.
func NewGashaponOrdersModel(conn *gorm.DB) GashaponOrdersModel {
	return &customGashaponOrdersModel{
		defaultGashaponOrdersModel: newGashaponOrdersModel(conn),
	}
}
