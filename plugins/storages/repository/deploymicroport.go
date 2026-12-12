package storage

import (
	"fmt"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"go.uber.org/zap"
)

func (s *DeployInfoStorage) GetAllDeployMicroPort() ([]model.DeployMicroPort, error) {
	var info []model.DeployMicroPort
	result := s.db.Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return info, nil
}

func (s *DeployInfoStorage) SaveDeployMicroPort(info []model.DeployMicroPort) error {
	result := s.db.Save(info)
	if result.Error != nil {
		s.log.Error("Failed to update record", zap.Error(result.Error))
		return result.Error
	}
	return nil
}

func (s *DeployInfoStorage) GetDeployMicroPortByFilter(filter *model.FilterMng) (*model.DeployMicroPort, error) {
	var info []model.DeployMicroPort
	result := filter.ApplyFilters(s.db.Current()).Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}

	if len(info) < 1 {
		return nil, fmt.Errorf("find deploy micro port info error, there is no record")
	}

	return &info[0], nil
}
