package infinite

import (
	"gorm.io/gorm"
)

var _ InfiniteAwardsModel = (*customInfiniteAwardsModel)(nil)

type (
	// InfiniteAwardsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customInfiniteAwardsModel.
	InfiniteAwardsModel interface {
		infiniteAwardsModel
		customInfiniteAwardsLogicModel
	}

	customInfiniteAwardsModel struct {
		*defaultInfiniteAwardsModel
	}

	customInfiniteAwardsLogicModel interface {
	}
)

// NewInfiniteAwardsModel returns a model for the database table.
func NewInfiniteAwardsModel(conn *gorm.DB) InfiniteAwardsModel {
	return &customInfiniteAwardsModel{
		defaultInfiniteAwardsModel: newInfiniteAwardsModel(conn),
	}
}
