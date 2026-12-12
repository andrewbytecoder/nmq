package storage

import (
	"errors"
	"fmt"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type DeployInfoStorage struct {
	db  *DBProvider
	log *zap.Logger
}

func (s *DeployInfoStorage) GetAllDeployIpInfo() ([]model.DeployIpInfo, error) {
	var info []model.DeployIpInfo
	result := s.db.Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return info, nil
}
func (s *DeployInfoStorage) Get(internalIp string) (*model.DeployIpInfo, error) {
	var info model.DeployIpInfo
	result := s.db.Where("internal_ip = ?", internalIp).First(&info)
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

// SaveIpInfo 更新记录，完全依赖主键进行数据更新，主键一致就进行update 主键不一致就进行insert
func (s *DeployInfoStorage) SaveIpInfo(info *model.DeployIpInfo) error {
	result := s.db.Save(info)
	if result.Error != nil {
		s.log.Error("Failed to update record", zap.Error(result.Error))
		return result.Error
	}
	return nil
}
func (s *DeployInfoStorage) UpdateStrict(info *model.DeployIpInfo) error {
	// 不依赖主键，完全依赖 Where条件进行数据更新
	result := s.db.Model(&model.IdcInfo{}).
		Where("internal_ip = ?", info.InternalIP).
		Updates(info)

	if result.Error != nil {
		s.log.Error("Failed to update IdcInfo", zap.Error(result.Error))
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("no record found with external_ip=%s, internal_ip=%s",
			info.ExternalIP, info.InternalIP)
	}

	return nil
}

func (s *DeployInfoStorage) DeleteIpInfo(internalIp string) error {
	result := s.db.Where("internal_ip = ?", internalIp).Delete(&model.DeployIpInfo{})
	if result.Error != nil {
		s.log.Error("Failed to delete record", zap.Error(result.Error))
		return result.Error
	}
	return nil
}

func (s *DeployInfoStorage) GetDeployIpInfoByFilter(filterMng *model.FilterMng) ([]model.DeployIpInfo, error) {
	var info []model.DeployIpInfo
	result := filterMng.ApplyFilters(s.db.Current()).Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return info, nil
}

func (s *DeployInfoStorage) GetNodeNameDeployIpMap() (map[string]model.DeployIpInfo, error) {
	var infos []model.DeployIpInfo
	result := s.db.Find(&infos)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	nodeNameDeployIpMap := make(map[string]model.DeployIpInfo)
	for _, info := range infos {
		nodeNameDeployIpMap[info.HostName] = info
	}

	return nodeNameDeployIpMap, nil
}

func (s *DeployInfoStorage) GetDeployIpInfoByHostName(hostName string) (*model.DeployIpInfo, error) {
	var info model.DeployIpInfo
	result := s.db.Where("host_name = ?", hostName).First(&info)
	if result.Error != nil {
		s.log.Error("Failed to query DeployIpInfo record", zap.Error(result.Error))
		return nil, result.Error
	}
	return &info, nil
}
