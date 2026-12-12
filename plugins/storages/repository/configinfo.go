package storage

import (
	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"go.uber.org/zap"
)

type ConfigDataStorage struct {
	db  *DBProvider
	log *zap.Logger
}

func (s *ConfigDataStorage) GetAllConfigDataInfo() ([]model.ConfigDataInfo, error) {
	var info []model.ConfigDataInfo
	result := s.db.Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return info, nil
}

func (s *ConfigDataStorage) GetConfigDataInfoByFilter(filterMng *model.FilterMng) ([]model.ConfigDataInfo, error) {
	var info []model.ConfigDataInfo
	result := filterMng.ApplyFilters(s.db.Current()).Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return info, nil
}

func (s *ConfigDataStorage) SaveConfigDataInfo(info []model.ConfigDataInfo) error {
	result := s.db.Save(info)
	if result.Error != nil {
		s.log.Error("Failed to update record", zap.Error(result.Error))
		return result.Error
	}
	return nil
}

func (s *ConfigDataStorage) GetAllConfigRegInfo() ([]model.ConfigRegInfo, error) {
	var info []model.ConfigRegInfo
	result := s.db.Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return info, nil
}

func (s *ConfigDataStorage) GetConfigRegInfoByFilter(filterMng *model.FilterMng) ([]model.ConfigRegInfo, error) {
	var info []model.ConfigRegInfo
	result := filterMng.ApplyFilters(s.db.Current()).Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return info, nil
}

func (s *ConfigDataStorage) SaveConfigRegInfo(info []model.ConfigRegInfo) error {
	result := s.db.Save(info)
	if result.Error != nil {
		s.log.Error("Failed to update record", zap.Error(result.Error))
		return result.Error
	}
	return nil
}
