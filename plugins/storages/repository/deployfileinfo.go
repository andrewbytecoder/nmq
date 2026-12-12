package storage

import (
	"fmt"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"go.uber.org/zap"
)

func (s *DeployInfoStorage) GetAllDeployFileInfo() ([]model.DeployFileInfo, error) {
	var info []model.DeployFileInfo
	result := s.db.Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return info, nil
}
func (s *DeployInfoStorage) GetDeployFileInfoByFilter(filterMng *model.FilterMng) ([]model.DeployFileInfo, error) {
	var info []model.DeployFileInfo
	result := filterMng.ApplyFilters(s.db.Current()).Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return info, nil
}

func (s *DeployInfoStorage) SaveDeployFileInfo(info []model.DeployFileInfo) error {
	result := s.db.Save(info)
	if result.Error != nil {
		s.log.Error("Failed to update record", zap.Error(result.Error))
		return result.Error
	}
	return nil
}

func (s *DeployInfoStorage) DeleteDeployFileInfoByFilter(filterMng *model.FilterMng) (int64, error) {
	if filterMng == nil || len(filterMng.GetFilters()) == 0 {
		return 0, fmt.Errorf("delete requires at least one filter condition")
	}
	result := filterMng.ApplyFilters(s.db.Current()).Delete(&model.DeployFileInfo{})
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return 0, result.Error
	}
	// 删除了多少行， 错误码
	return result.RowsAffected, nil
}
