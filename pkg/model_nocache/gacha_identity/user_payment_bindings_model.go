package gacha_identity

import (
	"gorm.io/gorm"
)

var _ UserPaymentBindingsModel = (*customUserPaymentBindingsModel)(nil)

type (
	// UserPaymentBindingsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customUserPaymentBindingsModel.
	UserPaymentBindingsModel interface {
		userPaymentBindingsModel
		customUserPaymentBindingsLogicModel
	}

	customUserPaymentBindingsModel struct {
		*defaultUserPaymentBindingsModel
	}

	customUserPaymentBindingsLogicModel interface {
	}
)

// NewUserPaymentBindingsModel returns a model for the database table.
func NewUserPaymentBindingsModel(conn *gorm.DB) UserPaymentBindingsModel {
	return &customUserPaymentBindingsModel{
		defaultUserPaymentBindingsModel: newUserPaymentBindingsModel(conn),
	}
}
