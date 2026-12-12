package storage

import (
	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"go.uber.org/zap"
)

func (s *DeployInfoStorage) GetAllDeployPort() ([]model.DeployPort, error) {
	var info []model.DeployPort
	result := s.db.Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
	}
	return info, result.Error
}

func (s *DeployInfoStorage) SaveDeployPortInfo(info *model.DeployPort) error {
	result := s.db.Save(info)
	if result.Error != nil {
		s.log.Error("Failed to save record", zap.Error(result.Error))
	}
	return result.Error
}

func (s *DeployInfoStorage) GetDeployPortByFilter(filter *model.FilterMng) ([]model.DeployPort, error) {
	var info []model.DeployPort
	result := filter.ApplyFilters(s.db.Current()).Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}

	return info, nil
}

func (s *DeployInfoStorage) DeleteDeployPortByFilter(filter *model.FilterMng) (int64, error) {
	result := filter.ApplyFilters(s.db.Current()).Delete(&model.DeployPort{})
	if result.Error != nil {
		s.log.Error("Failed to delete records", zap.Error(result.Error))
		return 0, result.Error
	}
	return result.RowsAffected, nil
}
