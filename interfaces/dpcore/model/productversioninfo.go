package model

// ProductVersionInfo 对应 product_version_info 表
type ProductVersionInfo struct {
	// 主键字段（来自嵌入式主键 ProVersionPriKey）
	ProductType    string `gorm:"column:product_type;primaryKey;not null"`    // 产品类型，作为联合主键的一部分
	ProductVersion string `gorm:"column:product_version;primaryKey;not null"` // 产品版本，作为联合主键的一部分
	ServiceName    string `gorm:"column:service_name;primaryKey;not null"`    // 服务名称，作为联合主键的一部分
	ServiceVersion string `gorm:"column:service_version;not null"`            // 服务版本，不能为空
	ChildName      string `gorm:"column:child_name;primaryKey;not null"`      // 子组件名称，作为联合主键的一部分
	ChildVersion   string `gorm:"column:child_version;not null"`              // 子组件版本，不能为空
	// 可写字段
	ProductTypeAlias      string `gorm:"column:product_type_alias"`      // 产品类型的别名
	RelatedUpgradeService string `gorm:"column:related_upgrade_service"` // 相关升级服务
}

// TableName 指定表名
func (ProductVersionInfo) TableName(namer Namer) string {
	return tableName(namer, "product_version_info")
}

// IProductVersionMng 产品版本管理接口，定义了对产品版本信息的各种操作方法
type IProductVersionMng interface {
	// GetAllProductVersion 获取所有产品版本信息
	// 返回值: ProductVersionInfo 切片和可能的错误
	GetAllProductVersion() ([]ProductVersionInfo, error)

	// SaveProductVersionSlice 保存多个产品版本信息
	// 参数 info: 产品版本信息数组
	SaveProductVersionSlice(info interface{}) error

	// GetProductVersionByFilter 根据过滤条件获取产品版本信息
	// 参数 filterMng: 过滤条件管理对象
	// 返回值: ProductVersionInfo 切片和可能的错误
	GetProductVersionByFilter(filterMng *FilterMng) ([]ProductVersionInfo, error)

	// DeleteProductVersionByFilter 根据过滤条件删除产品版本信息
	DeleteProductVersionByFilter(filterMng *FilterMng) (int64, error)
}
