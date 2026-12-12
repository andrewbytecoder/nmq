package model

// DeployIpInfo 代表数据库中的 deploy_ip_info 表，存储部署节点的IP信息
type DeployIpInfo struct {
	ID           int    `gorm:"column:id;" json:"id"`                                      // 记录ID，自增主键
	Type         string `gorm:"column:type;not null" json:"type"`                          // 节点类型，"MASTER" 或 "NODE"，不能为空
	InternalIP   string `gorm:"column:internal_ip;not null;primaryKey" json:"internal_ip"` // 内部IP地址，不能为空，是主键
	InternalIPv6 string `gorm:"column:internal_ipv6" json:"internal_ipv6,omitempty"`       // 内部IPv6地址，可选字段
	ExternalIP   string `gorm:"column:external_ip;not null" json:"external_ip"`            // 外部IP地址，不能为空
	ExternalIPv6 string `gorm:"column:external_ipv6" json:"external_ipv6,omitempty"`       // 外部IPv6地址，可选字段
	HostName     string `gorm:"column:host_name;not null" json:"host_name"`                // 主机名，不能为空
	HostIP       string `gorm:"column:host_ip;not null" json:"host_ip"`                    // 主机IP，不能为空
	HostUser     string `gorm:"column:host_user;not null" json:"host_user"`                // 主机用户名，不能为空
	HostUUID     string `gorm:"column:host_uuid" json:"host_uuid,omitempty"`               // 主机UUID，可选字段
	HostPwd      string `gorm:"column:host_pwd;not null" json:"host_pwd"`                  // 主机密码，不能为空
	Status       string `gorm:"column:status" json:"status"`                               // 状态："0"表示配置成功，"1"表示未配置或失败
	K8sGroupID   string `gorm:"column:k8s_group_id" json:"k8s_group_id,omitempty"`         // K8s组ID，可选字段
}

// TableName 重写GORM使用的表名为 `deploy_ip_info`
func (DeployIpInfo) TableName(namer Namer) string {
	return tableName(namer, "deploy_ip_info")
}

// IDeployIpInfoMng 部署IP信息管理接口，定义了对部署IP信息的各种操作方法
type IDeployIpInfoMng interface {
	// GetAllDeployIpInfo 获取所有部署IP信息
	// 返回值: DeployIpInfo 切片和可能的错误
	GetAllDeployIpInfo() ([]DeployIpInfo, error)

	// Get 根据内部IP获取部署IP信息
	// 参数 internalIp: 内部IP地址
	// 返回值: 对应的 DeployIpInfo 实例和可能的错误
	Get(internalIp string) (*DeployIpInfo, error)

	// SaveIpInfo 保存IP信息
	// 参数 info: 部署IP信息对象
	// 返回值: 可能的错误
	SaveIpInfo(info *DeployIpInfo) error

	// UpdateStrict 严格更新IP信息
	// 参数 info: 部署IP信息对象
	// 返回值: 可能的错误
	UpdateStrict(info *DeployIpInfo) error

	// DeleteIpInfo 根据内部IP删除部署IP信息
	// 参数 internalIp: 内部IP地址
	// 返回值: 可能的错误
	DeleteIpInfo(internalIp string) error

	// GetDeployIpInfoByFilter 根据过滤条件获取部署IP信息
	// 参数 filterMng: 过滤管理器
	// 返回值: 符合条件的 DeployIpInfo 切片和可能的错误
	GetDeployIpInfoByFilter(filterMng *FilterMng) ([]DeployIpInfo, error)

	// GetNodeNameDeployIpMap 获取节点名到部署IP信息的映射
	// 返回值: 节点名到 DeployIpInfo 的映射和可能的错误
	GetNodeNameDeployIpMap() (map[string]DeployIpInfo, error)

	// GetDeployIpInfoByHostName 根据主机名获取部署IP信息
	// 参数 hostName: 主机名
	// 返回值: 对应的 DeployIpInfo 实例和可能的错误
	GetDeployIpInfoByHostName(hostName string) (*DeployIpInfo, error)
}
