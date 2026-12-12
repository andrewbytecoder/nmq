package model

type RoleInfo struct {
	RoleName    string `gorm:"column:role_name;primaryKey" json:"roleName"`
	RoleID      int    `gorm:"column:role_id;uniqueIndex;not null" json:"roleId"`
	Description string `gorm:"column:description" json:"description"`
	CreateTime  int64  `gorm:"column:creat_time" json:"creatTime"`
	UpdateTime  int64  `gorm:"column:update_time" json:"updateTime"`
	Type        string `gorm:"column:type" json:"type"`
	ProductIDs  string `gorm:"column:productIds" json:"-"`
}

func (RoleInfo) TableName(namer Namer) string { return tableName(namer, "role_info") }

type RoleResourceRelation struct {
	RoleName   string `gorm:"column:role_name;primaryKey" json:"roleName"`
	ResourceID int64  `gorm:"column:resource_id;primaryKey" json:"resourceId"`
}

func (RoleResourceRelation) TableName(namer Namer) string {
	return tableName(namer, "role_resourceid_relation")
}

type IRoleRepository interface {
	CreateRole(role *RoleInfo, resourceIDs []int64) error
	GetAllRoles() ([]RoleInfo, error)
	GetRoleByName(roleName string) (*RoleInfo, error)
	GetRoleByID(roleID int) (*RoleInfo, error)
	GetRoleResourceIDs(roleName string) ([]int64, error)
}
