package infinite

import (
	"gorm.io/gorm"
)

var _ InfiniteOutboxEventsModel = (*customInfiniteOutboxEventsModel)(nil)

type (
	// InfiniteOutboxEventsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customInfiniteOutboxEventsModel.
	InfiniteOutboxEventsModel interface {
		infiniteOutboxEventsModel
		customInfiniteOutboxEventsLogicModel
	}

	customInfiniteOutboxEventsModel struct {
		*defaultInfiniteOutboxEventsModel
	}

	customInfiniteOutboxEventsLogicModel interface {
	}
)

// NewInfiniteOutboxEventsModel returns a model for the database table.
func NewInfiniteOutboxEventsModel(conn *gorm.DB) InfiniteOutboxEventsModel {
	return &customInfiniteOutboxEventsModel{
		defaultInfiniteOutboxEventsModel: newInfiniteOutboxEventsModel(conn),
	}
}
