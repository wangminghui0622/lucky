package infinite

import (
	"gorm.io/gorm"
)

var _ InfinitePoolsModel = (*customInfinitePoolsModel)(nil)

type (
	// InfinitePoolsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customInfinitePoolsModel.
	InfinitePoolsModel interface {
		infinitePoolsModel
		customInfinitePoolsLogicModel
	}

	customInfinitePoolsModel struct {
		*defaultInfinitePoolsModel
	}

	customInfinitePoolsLogicModel interface {
	}
)

// NewInfinitePoolsModel returns a model for the database table.
func NewInfinitePoolsModel(conn *gorm.DB) InfinitePoolsModel {
	return &customInfinitePoolsModel{
		defaultInfinitePoolsModel: newInfinitePoolsModel(conn),
	}
}
