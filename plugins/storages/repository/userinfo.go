package storage

import (
	"fmt"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"gorm.io/gorm"
)

type UserStorage struct {
	db *DBProvider
}

func (s *UserStorage) CreateUser(user *model.UserInfo) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var maxUserID int
		if err := tx.Model(&model.UserInfo{}).Select("COALESCE(MAX(user_id), 0)").Scan(&maxUserID).Error; err != nil {
			return fmt.Errorf("get max user id: %w", err)
		}
		user.UserID = maxUserID + 1
		return tx.Create(user).Error
	})
}

func (s *UserStorage) GetAllUsers() ([]model.UserInfo, error) {
	users := make([]model.UserInfo, 0)
	err := s.db.Order("user_id ASC").Find(&users).Error
	return users, err
}

func (s *UserStorage) GetUserByName(username string) (*model.UserInfo, error) {
	var user model.UserInfo
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *UserStorage) GetUserByID(userID int) (*model.UserInfo, error) {
	var user model.UserInfo
	if err := s.db.Where("user_id = ?", userID).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *UserStorage) UpdateUser(oldUsername string, user *model.UserInfo) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&model.UserInfo{}).Where("username = ?", oldUsername).Updates(map[string]any{
			"username":          user.UserName,
			"mobile":            user.Mobile,
			"phone":             user.Phone,
			"email":             user.Email,
			"update_time":       user.UpdateTime,
			"password_strategy": user.PasswordStrategy,
			"username_strategy": user.UserNameStrategy,
			"status":            user.Status,
			"role_name":         user.RoleName,
		})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}

func (s *UserStorage) UpdateUserPassword(username, password string, updateTime int64) error {
	result := s.db.Model(&model.UserInfo{}).Where("username = ?", username).
		Updates(map[string]any{"password": password, "update_time": updateTime})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (s *UserStorage) DeleteUser(username string) error {
	result := s.db.Where("username = ?", username).Delete(&model.UserInfo{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
