package storage

import (
	"errors"
	"fmt"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type IdcInfoStorage struct {
	db  *DBProvider
	log *zap.Logger
}

// Get 查询一条记录，使用联合主键查询
func (s *IdcInfoStorage) Get(externalIp, internalIp string) (*model.IdcInfo, error) {
	var info model.IdcInfo
	result := s.db.Where("external_ip = ? AND internal_ip = ?", externalIp, internalIp).First(&info)
	if result.Error != nil {
		// 数据本身不存在，根据需要看是否需要设置成错误返回
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			s.log.Error("Record not found", zap.Error(result.Error))
			return nil, gorm.ErrRecordNotFound
		}
		s.log.Error("Failed to query record", zap.Error(result.Error))
		return nil, result.Error
	}
	return &info, nil
}

func (s *IdcInfoStorage) GetIdcInfo() ([]model.IdcInfo, error) {
	var info []model.IdcInfo
	result := s.db.Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return info, nil
}

func (s *IdcInfoStorage) Create(info *model.IdcInfo) error {
	result := s.db.Create(info)
	if result.Error != nil {
		s.log.Error("Failed to create record", zap.Error(result.Error))
		return result.Error
	}
	return nil
}

func (s *IdcInfoStorage) Save(info *model.IdcInfo) error {
	result := s.db.Save(info)
	if result.Error != nil {
		s.log.Error("Failed to update record", zap.Error(result.Error))
		return result.Error
	}
	return nil
}

func (s *IdcInfoStorage) Delete(externalIp, internalIp string) error {
	result := s.db.Where("external_ip = ? AND internal_ip = ?", externalIp, internalIp).Delete(&model.IdcInfo{})
	if result.Error != nil {
		s.log.Error("Failed to delete record", zap.Error(result.Error))
		return result.Error
	}
	return nil
}

func (s *IdcInfoStorage) UpdateStrict(info *model.IdcInfo) error {
	result := s.db.Model(&model.IdcInfo{}).
		Where("external_ip = ? AND internal_ip = ?", info.ExternalIP, info.InternalIp).
		Updates(map[string]interface{}{
			"host_ip":    info.HostIp,
			"idc_name":   info.IdcName,
			"vip":        info.Vip,
			"vip2":       info.Vip2,
			"dp_tool_ip": info.DpToolIp,
		})

	if result.Error != nil {
		s.log.Error("Failed to update IdcInfo", zap.Error(result.Error))
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("no record found with external_ip=%s, internal_ip=%s",
			info.ExternalIP, info.InternalIp)
	}

	return nil
}

func (s *IdcInfoStorage) GetIdcInfoByIdcName(idcName string) ([]model.IdcInfo, error) {
	var info []model.IdcInfo
	result := s.db.Where("idc_name = ?", idcName).Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return info, nil
}
