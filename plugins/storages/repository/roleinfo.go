package storage

import (
	"fmt"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"gorm.io/gorm"
)

type RoleStorage struct {
	db *DBProvider
}

func (s *RoleStorage) CreateRole(role *model.RoleInfo, resourceIDs []int64) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var maxRoleID int
		if err := tx.Model(&model.RoleInfo{}).Select("COALESCE(MAX(role_id), 0)").Scan(&maxRoleID).Error; err != nil {
			return fmt.Errorf("get max role id: %w", err)
		}
		role.RoleID = maxRoleID + 1
		if err := tx.Create(role).Error; err != nil {
			return err
		}
		if len(resourceIDs) == 0 {
			return nil
		}
		relations := make([]model.RoleResourceRelation, 0, len(resourceIDs))
		seen := make(map[int64]struct{}, len(resourceIDs))
		for _, resourceID := range resourceIDs {
			if _, exists := seen[resourceID]; exists {
				continue
			}
			seen[resourceID] = struct{}{}
			relations = append(relations, model.RoleResourceRelation{RoleName: role.RoleName, ResourceID: resourceID})
		}
		return tx.Create(&relations).Error
	})
}

func (s *RoleStorage) GetAllRoles() ([]model.RoleInfo, error) {
	roles := make([]model.RoleInfo, 0)
	err := s.db.Order("role_id ASC").Find(&roles).Error
	return roles, err
}

func (s *RoleStorage) GetRoleByName(roleName string) (*model.RoleInfo, error) {
	var role model.RoleInfo
	if err := s.db.Where("role_name = ?", roleName).First(&role).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

func (s *RoleStorage) GetRoleByID(roleID int) (*model.RoleInfo, error) {
	var role model.RoleInfo
	if err := s.db.Where("role_id = ?", roleID).First(&role).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

func (s *RoleStorage) GetRoleResourceIDs(roleName string) ([]int64, error) {
	var resourceIDs []int64
	err := s.db.Model(&model.RoleResourceRelation{}).
		Where("role_name = ?", roleName).Order("resource_id ASC").Pluck("resource_id", &resourceIDs).Error
	return resourceIDs, err
}
