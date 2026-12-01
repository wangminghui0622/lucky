package infinite

import (
	"gorm.io/gorm"
)

var _ InfinitePrizesModel = (*customInfinitePrizesModel)(nil)

type (
	// InfinitePrizesModel is an interface to be customized, add more methods here,
	// and implement the added methods in customInfinitePrizesModel.
	InfinitePrizesModel interface {
		infinitePrizesModel
		customInfinitePrizesLogicModel
	}

	customInfinitePrizesModel struct {
		*defaultInfinitePrizesModel
	}

	customInfinitePrizesLogicModel interface {
	}
)

// NewInfinitePrizesModel returns a model for the database table.
func NewInfinitePrizesModel(conn *gorm.DB) InfinitePrizesModel {
	return &customInfinitePrizesModel{
		defaultInfinitePrizesModel: newInfinitePrizesModel(conn),
	}
}
