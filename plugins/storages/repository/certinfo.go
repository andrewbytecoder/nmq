package storage

import (
	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"go.uber.org/zap"
)

type CertInfoStorage struct {
	db  *DBProvider
	log *zap.Logger
}

func (s *CertInfoStorage) GetAllCertInfo() ([]model.CertInfo, error) {
	var info []model.CertInfo
	result := s.db.Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return info, nil

}

func (s *CertInfoStorage) SaveCertInfoSlice(infos []model.CertInfo) error {
	if len(infos) == 0 {
		return nil
	}
	return s.db.Save(&infos).Error
}

func (s *CertInfoStorage) DeleteCertInfoByProductID(productID string) error {
	return s.db.Current().Where("product_id = ?", productID).Delete(&model.CertInfo{}).Error
}
