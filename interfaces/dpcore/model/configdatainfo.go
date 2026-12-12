package model

// ConfigDataKey 配置数据的复合主键结构
type ConfigDataKey struct {
	ServiceID string `gorm:"column:service_id;primaryKey;type:varchar(255)" json:"serviceId"` // 服务ID，对应数据库列service_id，最大长度255
	DataKey   string `gorm:"column:data_key;primaryKey;type:varchar(255)" json:"dataKey"`     // 数据键，对应数据库列data_key，最大长度255
}

// ConfigDataInfo 对应Java中的ConfigDataBean实体，用于存储配置数据信息
type ConfigDataInfo struct {
	ConfigDataKey        // 嵌入复合主键结构
	ServiceName   string `gorm:"column:service_name;type:varchar(255)" json:"serviceName"` // 服务名称，对应数据库列service_name，最大长度255
	DataValue     string `gorm:"column:data_value;type:text" json:"dataValue"`             // 数据值，对应数据库列data_value，类型为text
	ReservedA     string `gorm:"column:reserved_a;type:varchar(255)" json:"reservedA"`     // 预留字段A，对应数据库列reserved_a，最大长度255
	ReservedB     string `gorm:"column:reserved_b;type:varchar(255)" json:"reservedB"`     // 预留字段B，对应数据库列reserved_b，最大长度255
}

// TableName 指定表名
func (ConfigDataInfo) TableName(namer Namer) string {
	return tableName(namer, "config_data")
}

// IConfigDataMng 配置数据管理接口，定义了对配置数据信息的操作方法
type IConfigDataMng interface {
	// GetAllConfigDataInfo 获取所有配置数据信息
	// 返回值: ConfigDataInfo 切片和可能的错误
	GetAllConfigDataInfo() ([]ConfigDataInfo, error)

	// GetConfigDataInfoByFilter 根据过滤条件获取配置数据信息
	// 参数 filterMng: 过滤管理器
	// 返回值: 符合条件的 ConfigDataInfo 切片和可能的错误
	GetConfigDataInfoByFilter(filterMng *FilterMng) ([]ConfigDataInfo, error)

	// SaveConfigDataInfo 保存配置数据信息
	// 参数 info: 要保存的配置数据信息切片
	// 返回值: 可能的错误
	SaveConfigDataInfo(info []ConfigDataInfo) error
}
