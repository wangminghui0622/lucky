package gacha_trade

import (
	"gorm.io/gorm"
)

var _ OrderStateLogsModel = (*customOrderStateLogsModel)(nil)

type (
	// OrderStateLogsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customOrderStateLogsModel.
	OrderStateLogsModel interface {
		orderStateLogsModel
		customOrderStateLogsLogicModel
	}

	customOrderStateLogsModel struct {
		*defaultOrderStateLogsModel
	}

	customOrderStateLogsLogicModel interface {
	}
)

// NewOrderStateLogsModel returns a model for the database table.
func NewOrderStateLogsModel(conn *gorm.DB) OrderStateLogsModel {
	return &customOrderStateLogsModel{
		defaultOrderStateLogsModel: newOrderStateLogsModel(conn),
	}
}
