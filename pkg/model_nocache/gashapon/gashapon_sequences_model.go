package gashapon

import (
	"gorm.io/gorm"
)

var _ GashaponSequencesModel = (*customGashaponSequencesModel)(nil)

type (
	// GashaponSequencesModel is an interface to be customized, add more methods here,
	// and implement the added methods in customGashaponSequencesModel.
	GashaponSequencesModel interface {
		gashaponSequencesModel
		customGashaponSequencesLogicModel
	}

	customGashaponSequencesModel struct {
		*defaultGashaponSequencesModel
	}

	customGashaponSequencesLogicModel interface {
	}
)

// NewGashaponSequencesModel returns a model for the database table.
func NewGashaponSequencesModel(conn *gorm.DB) GashaponSequencesModel {
	return &customGashaponSequencesModel{
		defaultGashaponSequencesModel: newGashaponSequencesModel(conn),
	}
}
