package storage

import (
	"fmt"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// DeployTaskStateStorage stores the most recent terminal deployment response.
// Only one row is retained because GetProgressV2 has no task ID after an NCP
// restart and therefore can only restore the last deployment result.
type DeployTaskStateStorage struct {
	db  *DBProvider
	log *zap.Logger
}

func (s *DeployTaskStateStorage) GetTaskStates() ([]model.DeployTaskState, error) {
	var states []model.DeployTaskState
	err := s.db.Find(&states).Error
	return states, err
}

func (s *DeployTaskStateStorage) GetTaskStateByFilter(filterMng *model.FilterMng) ([]model.DeployTaskState, error) {
	var info []model.DeployTaskState
	result := filterMng.ApplyFilters(s.db.Current()).Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return info, nil
}

func (s *DeployTaskStateStorage) SaveTaskState(info interface{}) error {
	var state model.DeployTaskState
	switch value := info.(type) {
	case model.DeployTaskState:
		state = value
	case *model.DeployTaskState:
		if value == nil {
			return fmt.Errorf("deploy task state is nil")
		}
		state = *value
	default:
		return fmt.Errorf("unsupported deploy task state type %T", info)
	}
	if state.TaskID == "" {
		return fmt.Errorf("deploy task ID is empty")
	}
	if state.ProgressJsonStr == "" {
		return fmt.Errorf("deploy progress JSON is empty")
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&model.DeployTaskState{}).Error; err != nil {
			return err
		}
		return tx.Create(&state).Error
	})
}
