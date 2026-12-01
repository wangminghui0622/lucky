package gashapon

import (
	"gorm.io/gorm"
)

var _ GashaponAwardsModel = (*customGashaponAwardsModel)(nil)

type (
	// GashaponAwardsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customGashaponAwardsModel.
	GashaponAwardsModel interface {
		gashaponAwardsModel
		customGashaponAwardsLogicModel
	}

	customGashaponAwardsModel struct {
		*defaultGashaponAwardsModel
	}

	customGashaponAwardsLogicModel interface {
	}
)

// NewGashaponAwardsModel returns a model for the database table.
func NewGashaponAwardsModel(conn *gorm.DB) GashaponAwardsModel {
	return &customGashaponAwardsModel{
		defaultGashaponAwardsModel: newGashaponAwardsModel(conn),
	}
}
