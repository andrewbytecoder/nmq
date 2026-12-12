package storage

import (
	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"go.uber.org/zap"
)

// GetAllSystemParam 获取所有系统参数
func (o *OperateStorage) GetAllSystemParam() ([]model.SystemParam, error) {
	var info []model.SystemParam
	result := o.db.Find(&info)
	if result.Error != nil {
		o.log.Error("Failed to query records", zap.Error(result.Error))
	}
	return info, result.Error
}

// SetSystemParams 设置系统参数
func (o *OperateStorage) SetSystemParams(s []model.SystemParam) error {
	result := o.db.Save(&s)
	if result.Error != nil {
		o.log.Error("Failed to query records", zap.Error(result.Error))
	}
	return result.Error
}

// GetSystemParamByFilter 根据过滤条件获取系统参数
func (o *OperateStorage) GetSystemParamByFilter(filterMng *model.FilterMng) ([]model.SystemParam, error) {
	var info []model.SystemParam
	result := filterMng.ApplyFilters(o.db.Current()).Find(&info)
	if result.Error != nil {
		o.log.Error("Failed to query records", zap.Error(result.Error))
	}
	return info, result.Error
}
