package infinite

import (
	"gorm.io/gorm"
)

var _ InfiniteOrdersModel = (*customInfiniteOrdersModel)(nil)

type (
	// InfiniteOrdersModel is an interface to be customized, add more methods here,
	// and implement the added methods in customInfiniteOrdersModel.
	InfiniteOrdersModel interface {
		infiniteOrdersModel
		customInfiniteOrdersLogicModel
	}

	customInfiniteOrdersModel struct {
		*defaultInfiniteOrdersModel
	}

	customInfiniteOrdersLogicModel interface {
	}
)

// NewInfiniteOrdersModel returns a model for the database table.
func NewInfiniteOrdersModel(conn *gorm.DB) InfiniteOrdersModel {
	return &customInfiniteOrdersModel{
		defaultInfiniteOrdersModel: newInfiniteOrdersModel(conn),
	}
}
