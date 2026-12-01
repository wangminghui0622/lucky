package gacha_assets

import (
	"gorm.io/gorm"
)

var _ PaymentCallbacksModel = (*customPaymentCallbacksModel)(nil)

type (
	// PaymentCallbacksModel is an interface to be customized, add more methods here,
	// and implement the added methods in customPaymentCallbacksModel.
	PaymentCallbacksModel interface {
		paymentCallbacksModel
		customPaymentCallbacksLogicModel
	}

	customPaymentCallbacksModel struct {
		*defaultPaymentCallbacksModel
	}

	customPaymentCallbacksLogicModel interface {
	}
)

// NewPaymentCallbacksModel returns a model for the database table.
func NewPaymentCallbacksModel(conn *gorm.DB) PaymentCallbacksModel {
	return &customPaymentCallbacksModel{
		defaultPaymentCallbacksModel: newPaymentCallbacksModel(conn),
	}
}
