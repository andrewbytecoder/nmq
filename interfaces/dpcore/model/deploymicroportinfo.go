package model

// DeployMicroPort 小型化部署端口信息
type DeployMicroPort struct {
	Name string `gorm:"primaryKey" json:"name"` // 指定为主键
	Port uint   `json:"port"`
}

// DeployPort 部署端口管理实体

// TableName 指定表名
func (DeployMicroPort) TableName(namer Namer) string {
	return tableName(namer, "deploy_micro_port_mng")
}

// IDeployMicroPortMng 部署端口管理接口，定义了对部署端口信息的操作方法
type IDeployMicroPortMng interface {
	// GetAllDeployMicroPort 获取所有部署端口信息
	// 返回值: DeployPort 切片和可能的错误
	GetAllDeployMicroPort() ([]DeployMicroPort, error)

	// SaveDeployMicroPort 保存端口信息
	// 参数 info: 端口信息对象
	// 返回值: 可能的错误
	SaveDeployMicroPort(info []DeployMicroPort) error

	// GetDeployMicroPortByFilter 根据过滤条件获取部署端口信息
	// 参数 filter: 过滤条件
	GetDeployMicroPortByFilter(filter *FilterMng) (*DeployMicroPort, error)
}
