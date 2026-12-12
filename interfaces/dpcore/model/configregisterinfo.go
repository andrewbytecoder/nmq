package model

// ConfigRegInfo 服务配置注册实体
// 对应表名：config_register
type ConfigRegInfo struct {
	ServiceID   string `gorm:"primaryKey;column:service_id;not null"` // 服务唯一ID
	ServiceName string `gorm:"column:service_name;not null"`          // 服务名称
	ServiceIP   string `gorm:"column:service_ip;not null"`            // 服务IP
	ServicePort string `gorm:"column:service_port"`                   // 服务端口
	Content     string `gorm:"type:text;column:content"`
}

// TableName 显式指定表名（防止 GORM 自动复数）
func (ConfigRegInfo) TableName(namer Namer) string {
	return tableName(namer, "config_register")
}

type IConfigRegMng interface {

	// GetAllConfigRegInfo 获取所有服务注册信息
	// 返回值：ConfigRegInfo切片和可能的错误信息
	GetAllConfigRegInfo() ([]ConfigRegInfo, error)

	// GetConfigRegInfoByFilter 通过指定过滤条件，获取服务注册信息
	// 返回值：ConfigRegInfo切片和可能的错误信息
	GetConfigRegInfoByFilter(filterMng *FilterMng) ([]ConfigRegInfo, error)

	// SaveConfigRegInfo 保存服务注册来的信息
	// 返回值：可能的错误信息
	SaveConfigRegInfo(info []ConfigRegInfo) error
}
