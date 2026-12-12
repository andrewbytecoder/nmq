package model

// DeployPort 表示 deploy_port_mng 表，用于管理部署端口信息
type DeployPort struct {
	ID             uint   `gorm:"primaryKey;autoIncrement;column:id" json:"id" validate:"required"`
	PortType       string `gorm:"type:varchar(125);not null;default:HTTP;column:port_type;index:idx_port_type" json:"portType" validate:"required,oneof=HTTP HTTPS TCP UDP GRPC METRICS HEALTH DB_CACHE DB_SQL MESSAGING CUSTOM"`
	PortValue      uint   `gorm:"not null;column:port_value;check:port_value BETWEEN 1 AND 65535" json:"portValue" validate:"required,min=1,max=65535"`
	UsingServiceID int    `gorm:"not null;default:0;column:using_service_top_id;index:idx_service_id" json:"usingServiceId"`
	NodeID         uint   `gorm:"not null;column:node_id;index:idx_node_id" json:"nodeId"`
	Namespace      string `gorm:"type:varchar(255);not null;default:'default';column:namespace;index:idx_namespace" json:"namespace"`
}

// DeployPort 部署端口管理实体

// TableName 指定表名
func (DeployPort) TableName(namer Namer) string {
	return tableName(namer, "deploy_port_mng")
}

// IDeployPortMng 部署端口管理接口，定义了对部署端口信息的操作方法
type IDeployPortMng interface {
	// GetAllDeployPort 获取所有部署端口信息
	// 返回值: DeployPort 切片和可能的错误
	GetAllDeployPort() ([]DeployPort, error)

	// GetDeployPortByFilter 获取部署端口信息，根据过滤条件
	// 返回值：DeployPort 切片和可能的错误
	GetDeployPortByFilter(filter *FilterMng) ([]DeployPort, error)

	// SaveDeployPortInfo 保存端口信息
	// 参数 info: 端口信息对象
	// 返回值: 可能的错误
	SaveDeployPortInfo(info *DeployPort) error

	// DeleteDeployPortByFilter 根据过滤条件删除部署端口信息
	DeleteDeployPortByFilter(filter *FilterMng) (int64, error)
}
