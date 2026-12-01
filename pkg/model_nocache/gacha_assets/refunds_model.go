package gacha_assets

import (
	"gorm.io/gorm"
)

var _ RefundsModel = (*customRefundsModel)(nil)

type (
	// RefundsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customRefundsModel.
	RefundsModel interface {
		refundsModel
		customRefundsLogicModel
	}

	customRefundsModel struct {
		*defaultRefundsModel
	}

	customRefundsLogicModel interface {
	}
)

// NewRefundsModel returns a model for the database table.
func NewRefundsModel(conn *gorm.DB) RefundsModel {
	return &customRefundsModel{
		defaultRefundsModel: newRefundsModel(conn),
	}
}
