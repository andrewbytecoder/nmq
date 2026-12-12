package model

// ProductPkgInfo matches Java JPA `product_pkg_info` (package upload / handlePkgZip metadata).
type ProductPkgInfo struct {
	K8sGroupID string `gorm:"column:k8s_group_id;primaryKey" json:"k8sGroupId"`
	MD5        string `gorm:"column:md5;primaryKey" json:"md5"`
	FileName   string `gorm:"column:file_name;primaryKey" json:"fileName"`
	Success    bool   `gorm:"column:success" json:"success"`
}

func (ProductPkgInfo) TableName(namer Namer) string { return tableName(namer, "product_pkg_info") }

type IProductPkgInfoMng interface {
	// GetAllProductPkgInfo 获取所有产品包信息
	// 返回值: ProductPkgInfo 切片和可能的错误
	GetAllProductPkgInfo() ([]ProductPkgInfo, error)

	// GetProductPkgInfoByFilter 根据过滤条件获取产品包信息
	// 参数 filterMng: 过滤管理器
	// 返回值: 符合条件的 ProductPkgInfo 切片和可能的错误
	GetProductPkgInfoByFilter(filterMng *FilterMng) ([]ProductPkgInfo, error)

	// SaveProductPkgInfo 保存产品包信息
	// 参数 info: 产品包信息数组
	// 返回值: 成功 nil, 错误: not nil
	SaveProductPkgInfo(value interface{}) error
}
