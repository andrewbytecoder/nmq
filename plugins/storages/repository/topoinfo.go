package storage

import (
	"time"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"go.uber.org/zap"
)

type TopoInfoStorage struct {
	db  *DBProvider
	log *zap.Logger
}

func (s *TopoInfoStorage) GetAllTopoInfo() ([]model.TopoInfo, error) {
	var info []model.TopoInfo
	result := s.db.Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return info, nil
}

func (s *TopoInfoStorage) GetDistinctServiceName() ([]string, error) {
	var serviceNames []string
	// 去重之后的service name, 按照正常逻辑来说本身都是唯一的
	result := s.db.Model(&model.TopoInfo{}).Distinct("service_name").Find(&serviceNames)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return serviceNames, nil
}

func (s *TopoInfoStorage) GetTopoById(id int) (*model.TopoInfo, error) {
	var info model.TopoInfo
	result := s.db.First(&info, id)
	if result.Error != nil {
		s.log.Error("Failed to query record", zap.Error(result.Error))
		return nil, result.Error
	}
	return &info, nil
}

func (s *TopoInfoStorage) GetTopByServiceName(serviceName string) ([]model.TopoInfo, error) {
	var info []model.TopoInfo
	result := s.db.Where("service_name = ?", serviceName).Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return info, nil
}

func (s *TopoInfoStorage) GetTopoByProductID(productID string) ([]model.TopoInfo, error) {
	var info []model.TopoInfo
	result := s.db.Where("product_id = ?", productID).Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return info, nil
}

func (s *TopoInfoStorage) GetTopoInfoByProductWithFilter(productID string, filterMng *model.FilterMng) ([]model.TopoInfo, error) {
	// 输出参数
	s.log.Info("GetTopoInfoByProductWithFilter", zap.String("productID", productID), zap.Any("filter", filterMng))
	// 创建查询条件
	var info []model.TopoInfo
	db := s.db.Where("product_id = ?", productID)
	result := filterMng.ApplyFilters(db).Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return info, nil
}

func (s *TopoInfoStorage) GetTopoInfoByFilter(filterMng *model.FilterMng) ([]model.TopoInfo, error) {
	var info []model.TopoInfo
	result := filterMng.ApplyFilters(s.db.Current()).Find(&info)
	if result.Error != nil {
		s.log.Error("Failed to query records", zap.Error(result.Error))
		return nil, result.Error
	}
	return info, nil
}

func (s *TopoInfoStorage) SaveTopoInfo(info *model.TopoInfo) error {
	fillTopoInfoTime(info)
	result := s.db.Save(info)
	if result.Error != nil {
		s.log.Error("Failed to save record", zap.Error(result.Error))
		return result.Error
	}
	return nil
}

func (s *TopoInfoStorage) SaveTopoInfoSlice(info []model.TopoInfo) error {
	// SQLite 会把零值 time.Time 写成 "0000-00-00 00:00:00"，读回时无法 Scan 为 time.Time，
	// 因此写入前将零值时间填充为当前时间
	now := time.Now()
	for i := range info {
		fillTopoInfoTime(&info[i], now)
	}
	result := s.db.Save(info)
	if result.Error != nil {
		s.log.Error("Failed to save records", zap.Error(result.Error))
		return result.Error
	}
	return nil
}

// fillTopoInfoTime 填充零值时间字段，默认使用当前时间
func fillTopoInfoTime(info *model.TopoInfo, times ...time.Time) {
	now := time.Now()
	if len(times) > 0 {
		now = times[0]
	}
	if info.CreatedDate.IsZero() {
		info.CreatedDate = now
	}
	if info.UpdatedDate.IsZero() {
		info.UpdatedDate = now
	}
}

func (s *TopoInfoStorage) GetTopoInfoMaxId() (int, error) {
	var info model.TopoInfo
	// 倒序查询数据并获取首个数据
	result := s.db.Order("id desc").First(&info)
	if result.Error != nil {
		s.log.Warn("Failed to query record", zap.Error(result.Error))
		return 0, result.Error
	}
	return info.ID, nil
}

func (s *TopoInfoStorage) DeleteTopoInfo(id int) error {
	result := s.db.Delete(&model.TopoInfo{}, id)
	if result.Error != nil {
		s.log.Error("Failed to delete record", zap.Error(result.Error))
		return result.Error
	}
	return nil
}

// DeleteTopoInfoBySlice 批量删除 topo 信息
// 参数：topo 信息切片
func (s *TopoInfoStorage) DeleteTopoInfoBySlice(topoInfos []model.TopoInfo) error {
	if len(topoInfos) == 0 {
		return nil // 空输入，直接返回
	}

	// 提取所有主键
	ids := make([]int, 0, len(topoInfos))
	for _, topo := range topoInfos {
		ids = append(ids, topo.ID)
	}

	if len(ids) == 0 {
		return nil
	}
	// 按照主键进行批量删除
	result := s.db.Delete(&model.TopoInfo{}, ids)
	if result.Error != nil {
		s.log.Error("Failed to delete records", zap.Error(result.Error))
		return result.Error
	}
	return nil
}

// DeleteTopoInfoByFilter 根据过滤条件批量删除 topo 信息
func (s *TopoInfoStorage) DeleteTopoInfoByFilter(filterMng *model.FilterMng) (int64, error) {
	result := filterMng.ApplyFilters(s.db.Current()).Delete(&model.TopoInfo{})
	if result.Error != nil {
		s.log.Error("Failed to delete records", zap.Error(result.Error))
		return 0, result.Error
	}

	return result.RowsAffected, nil
}
