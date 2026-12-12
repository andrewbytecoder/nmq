package storage

import (
	"time"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"gorm.io/gorm"
)

func AutoMigrate(s *Storage) error {
	s.RegisterMigrateFunc(func(db *gorm.DB) error {
		err := db.AutoMigrate(&model.ProductInfo{})
		if err != nil {
			return err
		}
		return nil
	})

	s.RegisterMigrateFunc(func(db *gorm.DB) error {
		return db.AutoMigrate(&model.ExtendMenu{})
	})

	s.RegisterMigrateFunc(func(db *gorm.DB) error {
		if err := db.AutoMigrate(&model.RoleInfo{}, &model.RoleResourceRelation{}); err != nil {
			return err
		}
		admin := model.RoleInfo{
			RoleName: "admin", RoleID: 1, Description: "admin role",
			CreateTime: time.Now().UnixMilli(), Type: "enable",
		}
		return db.Where("role_name = ?", admin.RoleName).FirstOrCreate(&admin).Error
	})

	s.RegisterMigrateFunc(func(db *gorm.DB) error {
		if err := db.AutoMigrate(&model.UserInfo{}); err != nil {
			return err
		}
		now := time.Now().UnixMilli()
		admin := model.UserInfo{
			UserName: "admin", UserID: 1,
			// NCP HMAC-SHA256("admin@123", "dp@tryBeBest@ysp").
			// FirstOrCreate deliberately preserves a password changed after bootstrap.
			Password:   "a582db181a38540de24a5b052b4671a5b5bce5b87b901fc8b990a9ece6d77220",
			CreateTime: now, UpdateTime: now, Status: "unlocked", RoleName: "admin",
		}
		return db.Where("username = ?", admin.UserName).FirstOrCreate(&admin).Error
	})

	s.RegisterMigrateFunc(func(db *gorm.DB) error {
		err := db.AutoMigrate(&model.IdcInfo{})
		if err != nil {
			return err
		}
		return nil
	})

	s.RegisterMigrateFunc(func(db *gorm.DB) error {
		err := db.AutoMigrate(&model.DeployIpInfo{})
		if err != nil {
			return err
		}
		return nil
	})

	s.RegisterMigrateFunc(func(db *gorm.DB) error {
		err := db.AutoMigrate(&model.DeployPort{})
		if err != nil {
			return err
		}
		return nil
	})

	s.RegisterMigrateFunc(func(db *gorm.DB) error {
		err := db.AutoMigrate(&model.TopoInfo{})
		if err != nil {
			return err
		}
		return nil
	})

	s.RegisterMigrateFunc(func(db *gorm.DB) error {
		err := db.AutoMigrate(&model.OperateLog{})
		if err != nil {
			return err
		}
		return nil
	})

	s.RegisterMigrateFunc(func(db *gorm.DB) error {
		err := db.AutoMigrate(&model.ServiceGroupMng{})
		if err != nil {
			return err
		}
		return nil
	})

	s.RegisterMigrateFunc(func(db *gorm.DB) error {
		err := db.AutoMigrate(&model.ConfigDataInfo{})
		if err != nil {
			return err
		}
		return nil
	})

	s.RegisterMigrateFunc(func(db *gorm.DB) error {
		err := db.AutoMigrate(&model.ProductVersionInfo{})
		if err != nil {
			return err
		}
		return nil
	})

	s.RegisterMigrateFunc(func(db *gorm.DB) error {
		err := db.AutoMigrate(&model.ProductPkgInfo{})
		if err != nil {
			return err
		}
		return nil
	})

	s.RegisterMigrateFunc(func(db *gorm.DB) error {
		err := db.AutoMigrate(&model.SystemParam{})
		if err != nil {
			return err
		}
		return nil
	})

	s.RegisterMigrateFunc(func(db *gorm.DB) error {
		err := db.AutoMigrate(&model.DeployMicroPort{})
		if err != nil {
			return err
		}
		return nil
	})

	s.RegisterMigrateFunc(func(db *gorm.DB) error {
		return db.AutoMigrate(&model.ServiceGroupInfo{})
	})

	s.RegisterMigrateFunc(func(db *gorm.DB) error {
		err := db.AutoMigrate(&model.DeployFileInfo{})
		if err != nil {
			return err
		}
		return nil
	})

	s.RegisterMigrateFunc(func(db *gorm.DB) error {
		return db.AutoMigrate(&model.ImagePublishCheckpoint{})
	})

	s.RegisterMigrateFunc(func(db *gorm.DB) error {
		err := db.AutoMigrate(&model.CertInfo{})
		if err != nil {
			return err
		}
		return nil
	})

	s.RegisterMigrateFunc(func(db *gorm.DB) error {
		err := db.AutoMigrate(&model.ConfigRegInfo{})
		if err != nil {
			return err
		}
		return nil
	})

	s.RegisterMigrateFunc(func(db *gorm.DB) error {
		return db.AutoMigrate(&model.PkgFileInfo{})
	})

	s.RegisterMigrateFunc(func(db *gorm.DB) error {
		return db.AutoMigrate(&model.DeployTaskState{})
	})

	return nil
}
