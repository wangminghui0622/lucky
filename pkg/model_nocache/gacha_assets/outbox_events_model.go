package gacha_assets

import (
	"gorm.io/gorm"
)

var _ OutboxEventsModel = (*customOutboxEventsModel)(nil)

type (
	// OutboxEventsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customOutboxEventsModel.
	OutboxEventsModel interface {
		outboxEventsModel
		customOutboxEventsLogicModel
	}

	customOutboxEventsModel struct {
		*defaultOutboxEventsModel
	}

	customOutboxEventsLogicModel interface {
	}
)

// NewOutboxEventsModel returns a model for the database table.
func NewOutboxEventsModel(conn *gorm.DB) OutboxEventsModel {
	return &customOutboxEventsModel{
		defaultOutboxEventsModel: newOutboxEventsModel(conn),
	}
}
