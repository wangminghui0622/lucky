package gacha_identity

import (
	"gorm.io/gorm"
)

var _ UserRealnameBindingsModel = (*customUserRealnameBindingsModel)(nil)

type (
	// UserRealnameBindingsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customUserRealnameBindingsModel.
	UserRealnameBindingsModel interface {
		userRealnameBindingsModel
		customUserRealnameBindingsLogicModel
	}

	customUserRealnameBindingsModel struct {
		*defaultUserRealnameBindingsModel
	}

	customUserRealnameBindingsLogicModel interface {
	}
)

// NewUserRealnameBindingsModel returns a model for the database table.
func NewUserRealnameBindingsModel(conn *gorm.DB) UserRealnameBindingsModel {
	return &customUserRealnameBindingsModel{
		defaultUserRealnameBindingsModel: newUserRealnameBindingsModel(conn),
	}
}
