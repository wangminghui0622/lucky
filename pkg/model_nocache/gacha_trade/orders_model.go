package gacha_trade

import (
	"gorm.io/gorm"
)

var _ OrdersModel = (*customOrdersModel)(nil)

type (
	// OrdersModel is an interface to be customized, add more methods here,
	// and implement the added methods in customOrdersModel.
	OrdersModel interface {
		ordersModel
		customOrdersLogicModel
	}

	customOrdersModel struct {
		*defaultOrdersModel
	}

	customOrdersLogicModel interface {
	}
)

// NewOrdersModel returns a model for the database table.
func NewOrdersModel(conn *gorm.DB) OrdersModel {
	return &customOrdersModel{
		defaultOrdersModel: newOrdersModel(conn),
	}
}
