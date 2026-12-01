package match

import (
	"gorm.io/gorm"
)

var _ MatchRecordsModel = (*customMatchRecordsModel)(nil)

type (
	// MatchRecordsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customMatchRecordsModel.
	MatchRecordsModel interface {
		matchRecordsModel
		customMatchRecordsLogicModel
	}

	customMatchRecordsModel struct {
		*defaultMatchRecordsModel
	}

	customMatchRecordsLogicModel interface {
	}
)

// NewMatchRecordsModel returns a model for the database table.
func NewMatchRecordsModel(conn *gorm.DB) MatchRecordsModel {
	return &customMatchRecordsModel{
		defaultMatchRecordsModel: newMatchRecordsModel(conn),
	}
}
