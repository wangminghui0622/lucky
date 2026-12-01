package match

import (
	"gorm.io/gorm"
)

var _ MatchOutboxEventsModel = (*customMatchOutboxEventsModel)(nil)

type (
	// MatchOutboxEventsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customMatchOutboxEventsModel.
	MatchOutboxEventsModel interface {
		matchOutboxEventsModel
		customMatchOutboxEventsLogicModel
	}

	customMatchOutboxEventsModel struct {
		*defaultMatchOutboxEventsModel
	}

	customMatchOutboxEventsLogicModel interface {
	}
)

// NewMatchOutboxEventsModel returns a model for the database table.
func NewMatchOutboxEventsModel(conn *gorm.DB) MatchOutboxEventsModel {
	return &customMatchOutboxEventsModel{
		defaultMatchOutboxEventsModel: newMatchOutboxEventsModel(conn),
	}
}
