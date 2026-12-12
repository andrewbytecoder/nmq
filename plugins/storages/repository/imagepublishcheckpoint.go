package storage

import (
	"fmt"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"go.uber.org/zap"
)

func (s *DeployInfoStorage) GetImagePublishCheckpointByFilter(filterMng *model.FilterMng) ([]model.ImagePublishCheckpoint, error) {
	var checkpoints []model.ImagePublishCheckpoint
	result := filterMng.ApplyFilters(s.db.Current()).Find(&checkpoints)
	if result.Error != nil {
		s.log.Error("Failed to query image publish checkpoints", zap.Error(result.Error))
	}
	return checkpoints, result.Error
}

func (s *DeployInfoStorage) SaveImagePublishCheckpoint(checkpoint *model.ImagePublishCheckpoint) error {
	if checkpoint == nil {
		return fmt.Errorf("image publish checkpoint is nil")
	}
	result := s.db.Save(checkpoint)
	if result.Error != nil {
		s.log.Error("Failed to save image publish checkpoint", zap.Error(result.Error))
	}
	return result.Error
}

func (s *DeployInfoStorage) DeleteImagePublishCheckpointByFilter(filterMng *model.FilterMng) (int64, error) {
	if filterMng == nil || len(filterMng.GetFilters()) == 0 {
		return 0, fmt.Errorf("delete requires at least one filter condition")
	}
	result := filterMng.ApplyFilters(s.db.Current()).Delete(&model.ImagePublishCheckpoint{})
	if result.Error != nil {
		s.log.Error("Failed to delete image publish checkpoints", zap.Error(result.Error))
	}
	return result.RowsAffected, result.Error
}
