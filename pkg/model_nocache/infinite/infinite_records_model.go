package infinite

import (
	"gorm.io/gorm"
)

var _ InfiniteRecordsModel = (*customInfiniteRecordsModel)(nil)

type (
	// InfiniteRecordsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customInfiniteRecordsModel.
	InfiniteRecordsModel interface {
		infiniteRecordsModel
		customInfiniteRecordsLogicModel
	}

	customInfiniteRecordsModel struct {
		*defaultInfiniteRecordsModel
	}

	customInfiniteRecordsLogicModel interface {
	}
)

// NewInfiniteRecordsModel returns a model for the database table.
func NewInfiniteRecordsModel(conn *gorm.DB) InfiniteRecordsModel {
	return &customInfiniteRecordsModel{
		defaultInfiniteRecordsModel: newInfiniteRecordsModel(conn),
	}
}
