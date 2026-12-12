package model

// ServiceGroupMng 对应Java中的ServiceGroupMngBean，用于管理服务组与Pod的关联关系
type ServiceGroupMng struct {
	ID       int    `gorm:"primaryKey;autoIncrement;column:id" json:"id"` // 主键ID，自增
	PodID    int    `gorm:"column:pod_id;not null" json:"podId"`          // Pod的ID，不能为空
	SystemID string `gorm:"column:system_id;not null" json:"systemId"`    // 系统ID，不能为空
}

// TableName 实现GORM的Table接口，指定表名为 service_group_mng
func (ServiceGroupMng) TableName(namer Namer) string {
	return tableName(namer, "service_group_mng")
}

// IServiceGroupMng 服务组管理接口，继承了服务组信息接口，并定义了对服务组管理的查询方法
type IServiceGroupMng interface {
	IServiceGroupInfo // 继承服务组信息接口

	// GetAllServiceGroupMng 获取所有服务组管理信息
	GetAllServiceGroupMng() ([]ServiceGroupMng, error)

	// GetServiceGroupMngByPodID 根据PodID获取服务组管理信息
	GetServiceGroupMngByPodID(podID int) ([]ServiceGroupMng, error)

	// GetServiceGroupMngBySystemID 根据系统ID获取服务组管理信息
	GetServiceGroupMngBySystemID(systemId string) ([]ServiceGroupMng, error)
	ReplaceServiceGroupInfo(productID string, infos []ServiceGroupInfo) error
	DeleteServiceGroupBySystemID(systemID string) error
}

// ServiceGroupInfo 对应数据库表 service_group_info，用于存储服务组的基本信息
type ServiceGroupInfo struct {
	// 复合主键字段（来自 EmbeddedId）
	ProductID string `gorm:"column:product_id;primaryKey;not null" json:"productId"`        // 产品ID，作为联合主键的一部分，不能为空
	GroupType string `gorm:"column:group_type;primaryKey;not null" json:"serviceGroupType"` // 组类型，作为联合主键的一部分，不能为空
	GroupName string `gorm:"column:group_name;primaryKey;not null" json:"serviceGroupName"` // 组名称，作为联合主键的一部分，不能为空

	ServiceName string `gorm:"column:service_name;primaryKey;not null" json:"serviceName"`

	// 可写字段
	SystemID string `gorm:"column:system_id;not null" json:"systemId"` // 系统ID，不能为空
}

// TableName 指定表名为 service_group_info
func (ServiceGroupInfo) TableName(namer Namer) string {
	return tableName(namer, "service_group_info")
}

// IServiceGroupInfo 服务组信息接口，定义了对服务组信息的查询方法
type IServiceGroupInfo interface {
	// GetAllServiceGroupInfo 获取所有服务组信息
	GetAllServiceGroupInfo() ([]ServiceGroupInfo, error)

	// GetServiceGroupInfoBySystemID 根据系统ID获取服务组信息
	GetServiceGroupInfoBySystemID(systemID string) ([]ServiceGroupInfo, error)
	GetServiceGroupInfoByProductID(productID string) ([]ServiceGroupInfo, error)
}
