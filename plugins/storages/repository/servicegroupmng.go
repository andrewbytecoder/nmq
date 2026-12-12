package storage

import (
	"fmt"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type ServiceGroupMngStorage struct {
	db  *DBProvider
	log *zap.Logger
}

func (s *ServiceGroupMngStorage) GetAllServiceGroupMng() ([]model.ServiceGroupMng, error) {
	var serviceGroupMng []model.ServiceGroupMng
	err := s.db.Find(&serviceGroupMng).Error
	if err != nil {
		s.log.Error("Failed to query records", zap.Error(err))
		return nil, err
	}
	return serviceGroupMng, err
}

func (s *ServiceGroupMngStorage) GetServiceGroupMngByPodID(podId int) ([]model.ServiceGroupMng, error) {
	var serviceGroupMng []model.ServiceGroupMng
	err := s.db.Where("pod_id = ?", podId).Find(&serviceGroupMng).Error
	if err != nil {
		s.log.Error("Failed to query records", zap.Error(err))
		return nil, err
	}
	return serviceGroupMng, err
}

func (s *ServiceGroupMngStorage) GetServiceGroupMngBySystemID(systemId string) ([]model.ServiceGroupMng, error) {
	var serviceGroupMng []model.ServiceGroupMng
	err := s.db.Where("system_id = ?", systemId).Find(&serviceGroupMng).Error
	if err != nil {
		s.log.Error("Failed to query records", zap.Error(err))
		return nil, err
	}
	return serviceGroupMng, err
}

// Service group info 实现

func (s *ServiceGroupMngStorage) GetAllServiceGroupInfo() ([]model.ServiceGroupInfo, error) {
	var serviceGroupInfo []model.ServiceGroupInfo
	err := s.db.Find(&serviceGroupInfo).Error
	if err != nil {
		s.log.Error("Failed to query records", zap.Error(err))
		return nil, err
	}
	return serviceGroupInfo, err
}
func (s *ServiceGroupMngStorage) GetServiceGroupInfoBySystemID(systemID string) ([]model.ServiceGroupInfo, error) {
	var serviceGroupInfo []model.ServiceGroupInfo
	err := s.db.Where("system_id = ?", systemID).Find(&serviceGroupInfo).Error
	if err != nil {
		s.log.Error("Failed to query records", zap.Error(err))
		return nil, err
	}
	return serviceGroupInfo, err
}

func (s *ServiceGroupMngStorage) GetServiceGroupInfoByProductID(productID string) ([]model.ServiceGroupInfo, error) {
	var infos []model.ServiceGroupInfo
	if err := s.db.Where("product_id = ?", productID).Order("group_type, group_name, service_name").Find(&infos).Error; err != nil {
		return nil, err
	}
	return infos, nil
}

func (s *ServiceGroupMngStorage) ReplaceServiceGroupInfo(productID string, infos []model.ServiceGroupInfo) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var oldInfos []model.ServiceGroupInfo
		if err := tx.Where("product_id = ?", productID).Find(&oldInfos).Error; err != nil {
			return err
		}
		oldGroups := serviceGroupSystemIDs(oldInfos)
		newGroups := serviceGroupSystemIDs(infos)
		migratedMembers := make([]model.ServiceGroupMng, 0)
		for key, oldSystemID := range oldGroups {
			newSystemID, exists := newGroups[key]
			if exists && newSystemID == oldSystemID {
				continue
			}
			var members []model.ServiceGroupMng
			if err := tx.Where("system_id = ?", oldSystemID).Find(&members).Error; err != nil {
				return err
			}
			if err := tx.Where("system_id = ?", oldSystemID).Delete(&model.ServiceGroupMng{}).Error; err != nil {
				return err
			}
			if exists {
				for _, member := range members {
					member.ID = 0
					member.SystemID = newSystemID
					migratedMembers = append(migratedMembers, member)
				}
			}
		}
		if len(migratedMembers) > 0 {
			if err := tx.Create(&migratedMembers).Error; err != nil {
				return fmt.Errorf("migrate service group membership: %w", err)
			}
		}
		if err := tx.Where("product_id = ?", productID).Delete(&model.ServiceGroupInfo{}).Error; err != nil {
			return err
		}
		if len(infos) > 0 {
			if err := tx.Create(&infos).Error; err != nil {
				return fmt.Errorf("save service group info: %w", err)
			}
		}
		return nil
	})
}

func (s *ServiceGroupMngStorage) DeleteServiceGroupBySystemID(systemID string) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("system_id = ?", systemID).Delete(&model.ServiceGroupMng{}).Error; err != nil {
			return err
		}
		return tx.Where("system_id = ?", systemID).Delete(&model.ServiceGroupInfo{}).Error
	})
}

func serviceGroupSystemIDs(infos []model.ServiceGroupInfo) map[string]string {
	result := make(map[string]string)
	for _, info := range infos {
		result[info.ProductID+"\x00"+info.GroupType+"\x00"+info.GroupName] = info.SystemID
	}
	return result
}
