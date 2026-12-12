package model

import "time"

// TopoInfo represents topology information stored in top_info.
// https://gorm.io/zh_CN/docs/composite_primary_key.html 联合主键，Int类型默认自增，自增的情况下不能有联合主键
// 因此必须显示指定ID为int类型，并且不自增 autoIncrement:false
type TopoInfo struct {
	ID              int       `gorm:"column:id;primaryKey;autoIncrement:false" json:"id"`
	ProductID       string    `gorm:"column:product_id;primaryKey" json:"productId,omitempty"`
	K8sGroupID      string    `gorm:"column:k8s_group_id" json:"k8sGroupId,omitempty"`
	ParentID        int       `gorm:"column:parent_id;not null" json:"parentId"`
	NodeType        string    `gorm:"column:node_type;not null" json:"nodeType"`
	NodeName        string    `gorm:"column:node_name;not null" json:"nodeName"`
	NodeIP          string    `gorm:"column:node_ip;not null" json:"nodeIp"`
	Port            *int      `gorm:"column:port" json:"port,omitempty"`
	NodeDesc        string    `gorm:"column:node_description" json:"nodeDescription,omitempty"`
	ServiceName     string    `gorm:"column:service_name" json:"serviceName,omitempty"`
	VersionNo       string    `gorm:"column:version_no" json:"versionNo,omitempty"`
	OldVersionNo    string    `gorm:"column:old_version_no" json:"oldVersionNo,omitempty"`
	OperType        string    `gorm:"-" json:"operType,omitempty"`
	InstanceID      string    `gorm:"column:instance_id" json:"instanceId,omitempty"`
	InstanceName    string    `gorm:"column:instance_name" json:"instanceName,omitempty"`
	Group           string    `gorm:"column:group" json:"group,omitempty"`
	OldGroup        string    `gorm:"column:old_group" json:"oldGroup,omitempty"`
	ServiceGroup    string    `gorm:"column:service_group" json:"serviceGroup,omitempty"`
	OldServiceGroup string    `gorm:"column:old_service_group" json:"oldServiceGroup,omitempty"`
	Replicas        int       `gorm:"column:replicas" json:"replicas"`
	Role            string    `gorm:"column:role" json:"role,omitempty"`
	Kind            string    `gorm:"column:kind" json:"kind,omitempty"`
	Status          string    `gorm:"column:status;not null" json:"status"`
	AddedStatus     string    `gorm:"column:added_status" json:"addedStatus,omitempty"`
	XAxis           string    `gorm:"column:x_axis" json:"x_axis,omitempty"`
	YAxis           string    `gorm:"column:y_axis" json:"y_axis,omitempty"`
	CreatedDate     time.Time `gorm:"column:created_date;not null" json:"createdDate"`
	UpdatedDate     time.Time `gorm:"column:updated_date" json:"updatedDate,omitempty"`
	CreatedBy       string    `gorm:"column:created_by;not null" json:"createdBy"`
	UpdatedBy       string    `gorm:"column:updated_by" json:"updatedBy,omitempty"`
	Tier            string    `gorm:"column:tier" json:"tier,omitempty"`
}

func (TopoInfo) TableName(namer Namer) string {
	return tableName(namer, "top_info")
}

type ITopoInfoMng interface {
	GetAllTopoInfo() ([]TopoInfo, error)
	GetDistinctServiceName() ([]string, error)
	GetTopoById(id int) (*TopoInfo, error)
	GetTopByServiceName(serviceName string) ([]TopoInfo, error)
	GetTopoByProductID(productID string) ([]TopoInfo, error)
	GetTopoInfoByProductWithFilter(productID string, filterMng *FilterMng) ([]TopoInfo, error)
	GetTopoInfoByFilter(filterMng *FilterMng) ([]TopoInfo, error)
	SaveTopoInfoSlice(infos []TopoInfo) error
	GetTopoInfoMaxId() (int, error)
	DeleteTopoInfo(id int) error
	DeleteTopoInfoBySlice(topoInfos []TopoInfo) error
	DeleteTopoInfoByFilter(filterMng *FilterMng) (int64, error)
}

const NodeTypeMaster = "MASTER"
const NodeTypeNode = "NODE"
const NodeTypePod = "POD"
const NodeTypeBase = "BASE"
const NodeTypeCore = "CORE"

const StatusNotDeployed = "0"
const StatusDeployed = "1"
const StatusRunning = "2"
