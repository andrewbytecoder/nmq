package storage

import (
	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PkgFileStorage struct {
	db *DBProvider
}

func (s *PkgFileStorage) GetAllPkgFileInfo() ([]model.PkgFileInfo, error) {
	var infos []model.PkgFileInfo
	err := s.db.Order("node_ip, file_name, file_path").Find(&infos).Error
	return infos, err
}

func (s *PkgFileStorage) GetPkgFileInfoByFileName(fileName string) ([]model.PkgFileInfo, error) {
	var infos []model.PkgFileInfo
	err := s.db.Where("file_name = ?", fileName).Order("node_ip, file_path").Find(&infos).Error
	return infos, err
}

func (s *PkgFileStorage) ReplacePkgFileInfoByNode(nodeIP, hostName string, infos []model.PkgFileInfo) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		query := tx.Where("node_ip = ?", nodeIP)
		if hostName != "" {
			query = query.Or("host_name = ?", hostName)
		}
		if err := query.Delete(&model.PkgFileInfo{}).Error; err != nil {
			return err
		}
		if len(infos) == 0 {
			return nil
		}
		for index := range infos {
			infos[index].NodeIP = nodeIP
			infos[index].HostName = hostName
		}
		return tx.Create(&infos).Error
	})
}

func (s *PkgFileStorage) SavePkgFileInfo(info *model.PkgFileInfo) error {
	return s.db.Current().Clauses(clause.OnConflict{UpdateAll: true}).Create(info).Error
}

func (s *PkgFileStorage) DeletePkgFileInfo(nodeIP, filePath string) error {
	return s.db.Where("node_ip = ? AND file_path = ?", nodeIP, filePath).Delete(&model.PkgFileInfo{}).Error
}
