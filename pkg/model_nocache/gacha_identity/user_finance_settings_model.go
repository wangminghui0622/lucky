package gacha_identity

import (
	"gorm.io/gorm"
)

var _ UserFinanceSettingsModel = (*customUserFinanceSettingsModel)(nil)

type (
	// UserFinanceSettingsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customUserFinanceSettingsModel.
	UserFinanceSettingsModel interface {
		userFinanceSettingsModel
		customUserFinanceSettingsLogicModel
	}

	customUserFinanceSettingsModel struct {
		*defaultUserFinanceSettingsModel
	}

	customUserFinanceSettingsLogicModel interface {
	}
)

// NewUserFinanceSettingsModel returns a model for the database table.
func NewUserFinanceSettingsModel(conn *gorm.DB) UserFinanceSettingsModel {
	return &customUserFinanceSettingsModel{
		defaultUserFinanceSettingsModel: newUserFinanceSettingsModel(conn),
	}
}
