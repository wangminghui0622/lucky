package match

import (
	"gorm.io/gorm"
)

var _ MatchPurchaseIntentsModel = (*customMatchPurchaseIntentsModel)(nil)

type (
	// MatchPurchaseIntentsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customMatchPurchaseIntentsModel.
	MatchPurchaseIntentsModel interface {
		matchPurchaseIntentsModel
		customMatchPurchaseIntentsLogicModel
	}

	customMatchPurchaseIntentsModel struct {
		*defaultMatchPurchaseIntentsModel
	}

	customMatchPurchaseIntentsLogicModel interface {
	}
)

// NewMatchPurchaseIntentsModel returns a model for the database table.
func NewMatchPurchaseIntentsModel(conn *gorm.DB) MatchPurchaseIntentsModel {
	return &customMatchPurchaseIntentsModel{
		defaultMatchPurchaseIntentsModel: newMatchPurchaseIntentsModel(conn),
	}
}
