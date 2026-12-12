package storage

import (
	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"go.uber.org/zap"
)

type ProductInfoStorage struct {
	db  *DBProvider
	log *zap.Logger
}

func (s *ProductInfoStorage) GetAllProductInfo() ([]model.ProductInfo, error) {
	var info []model.ProductInfo
	result := s.db.Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return info, nil
}

func (s *ProductInfoStorage) GetProductEntryMap() (map[string]model.ProductInfo, error) {
	var info []model.ProductInfo
	result := s.db.Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	productEntryMap := make(map[string]model.ProductInfo)
	for _, v := range info {
		productEntryMap[v.ProductID] = v
	}
	return productEntryMap, nil
}

func (s *ProductInfoStorage) GetProductInfoByFilter(filterMng *model.FilterMng) ([]model.ProductInfo, error) {
	var info []model.ProductInfo
	result := filterMng.ApplyFilters(s.db.Current()).Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return info, nil
}

func (s *ProductInfoStorage) DeleteProductInfoByFilter(filterMng *model.FilterMng) (int64, error) {
	result := filterMng.ApplyFilters(s.db.Current()).Delete(&model.ProductInfo{})
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return 0, result.Error
	}
	return result.RowsAffected, nil
}

func (s *ProductInfoStorage) SaveProductInfo(info *model.ProductInfo) error {
	result := s.db.Save(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return result.Error
	}
	return nil
}

func (s *ProductInfoStorage) GetAllExtendMenus() ([]model.ExtendMenu, error) {
	var menus []model.ExtendMenu
	result := s.db.Find(&menus)
	if result.Error != nil {
		s.log.Error("Failed to query extend menus", zap.Error(result.Error))
		return nil, result.Error
	}
	return menus, nil
}

func (s *ProductInfoStorage) SaveExtendMenu(menu *model.ExtendMenu) error {
	if err := s.db.Save(menu).Error; err != nil {
		s.log.Error("Failed to save extend menu", zap.Error(err))
		return err
	}
	return nil
}

// product version info 实现

// GetAllProductVersion 获取所有产品版本信息
func (s *ProductInfoStorage) GetAllProductVersion() ([]model.ProductVersionInfo, error) {
	var info []model.ProductVersionInfo
	result := s.db.Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return info, nil
}

func (s *ProductInfoStorage) SaveProductVersionSlice(info interface{}) error {
	result := s.db.Save(info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return result.Error
	}

	return nil
}

func (s *ProductInfoStorage) GetProductVersionByFilter(filterMng *model.FilterMng) ([]model.ProductVersionInfo, error) {
	var info []model.ProductVersionInfo
	result := filterMng.ApplyFilters(s.db.Current()).Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return info, nil
}

func (s *ProductInfoStorage) DeleteProductVersionByFilter(filterMng *model.FilterMng) (int64, error) {
	result := filterMng.ApplyFilters(s.db.Current()).Delete(&model.ProductVersionInfo{})
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return 0, result.Error
	}
	return result.RowsAffected, nil
}

func (s *ProductInfoStorage) GetAllProductPkgInfo() ([]model.ProductPkgInfo, error) {
	var info []model.ProductPkgInfo
	result := s.db.Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return info, nil
}

func (s *ProductInfoStorage) GetProductPkgInfoByFilter(filterMng *model.FilterMng) ([]model.ProductPkgInfo, error) {
	var info []model.ProductPkgInfo
	result := filterMng.ApplyFilters(s.db.Current()).Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return info, nil
}

func (s *ProductInfoStorage) SaveProductPkgInfo(value interface{}) error {
	result := s.db.Save(value)
	if result.Error != nil {
		s.log.Error("Failed to create records", zap.Error(result.Error))
		return result.Error
	}
	return nil
}
