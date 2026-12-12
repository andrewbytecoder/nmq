package model

type ProductInfo struct {
	ProductID      string `gorm:"primaryKey;column:product_id;type:varchar(255);not null" json:"product_id"`
	ProductName    string `gorm:"column:product_name;type:varchar(255);not null" json:"product_name"`
	ProductType    string `gorm:"column:product_type;type:varchar(255);not null" json:"product_type"`
	ProductVersion string `gorm:"column:product_version;type:varchar(255);not null" json:"product_version"`
	LastVersion    string `gorm:"column:last_version;type:varchar(255)" json:"last_version,omitempty"`
	UpgradeVersion string `gorm:"column:upgrade_version;type:varchar(255)" json:"upgrade_version,omitempty"`
	TopoFileName   string `gorm:"column:topo_file_name;type:varchar(255)" json:"topo_file_name,omitempty"`
}

func (ProductInfo) TableName(namer Namer) string {
	return tableName(namer, "product_info")
}

type IProductInfoMng interface {
	// GetAllProductInfo 获取所有产品信息
	// @return []ProductInfo 所有产品信息
	GetAllProductInfo() ([]ProductInfo, error)

	// GetProductEntryMap 获取所有产品信息
	// @return map[string]ProductInfo 所有产品信息， key 为产品ID
	GetProductEntryMap() (map[string]ProductInfo, error)

	// SaveProductInfo 保存产品信息
	// @param info 产品信息
	// @return error 错误
	SaveProductInfo(info *ProductInfo) error

	// GetProductInfoByFilter 获取产品信息
	// @param filterMng 过滤条件管理器
	// @return []ProductInfo 所有产品信息
	GetProductInfoByFilter(filterMng *FilterMng) ([]ProductInfo, error)

	// DeleteProductInfoByFilter 删除产品信息
	DeleteProductInfoByFilter(filterMng *FilterMng) (int64, error)
}
