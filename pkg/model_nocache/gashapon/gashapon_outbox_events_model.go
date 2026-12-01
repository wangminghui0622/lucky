package gashapon

import (
	"gorm.io/gorm"
)

var _ GashaponOutboxEventsModel = (*customGashaponOutboxEventsModel)(nil)

type (
	// GashaponOutboxEventsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customGashaponOutboxEventsModel.
	GashaponOutboxEventsModel interface {
		gashaponOutboxEventsModel
		customGashaponOutboxEventsLogicModel
	}

	customGashaponOutboxEventsModel struct {
		*defaultGashaponOutboxEventsModel
	}

	customGashaponOutboxEventsLogicModel interface {
	}
)

// NewGashaponOutboxEventsModel returns a model for the database table.
func NewGashaponOutboxEventsModel(conn *gorm.DB) GashaponOutboxEventsModel {
	return &customGashaponOutboxEventsModel{
		defaultGashaponOutboxEventsModel: newGashaponOutboxEventsModel(conn),
	}
}
