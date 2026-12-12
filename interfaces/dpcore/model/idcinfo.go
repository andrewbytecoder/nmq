package model

// IdcInfo 表示 IDC（互联网数据中心）信息，对应数据库表 idc_info
type IdcInfo struct {
	// 对外ip地址信息，作为联合主键，不能为空
	ExternalIP string `gorm:"primaryKey;column:external_ip;not null" json:"ip"`
	// 内网ip地址信息，作为联合主键，不能为空
	InternalIp string `gorm:"primaryKey;column:internal_ip;not null" json:"internalIp"`
	// hostIp Ovn 网络，k8s网络平面Ip地址
	HostIp string `gorm:"column:host_ip" json:"hostIp"`
	// 机房名称
	IdcName string `gorm:"column:idc_name" json:"name"`
	// VIP地址
	Vip string `gorm:"column:vip" json:"vip"`
	// 第二个VIP地址
	Vip2 string `gorm:"column:vip2" json:"vip2"`
	// DP工具IP地址
	DpToolIp string `gorm:"column:dp_tool_ip" json:"dpToolIp"`
}

// TableName 指定数据库表名为 idc_info
func (IdcInfo) TableName(namer Namer) string {
	return tableName(namer, "idc_info")
}

// IIdcInfoMng 定义了IDC信息管理的接口方法
type IIdcInfoMng interface {
	// GetIdcInfo 获取所有IDC信息
	GetIdcInfo() ([]IdcInfo, error)
	// Get 根据外部IP和内部IP获取IDC信息
	Get(externalIp, internalIp string) (*IdcInfo, error)
	// Save 保存IDC信息
	Save(info *IdcInfo) error
	// UpdateStrict 严格更新IDC信息
	UpdateStrict(info *IdcInfo) error
	// Delete 根据外部IP和内部IP删除IDC信息
	Delete(externalIp, internalIp string) error
	// GetIdcInfoByIdcName 根据IDC名称获取IDC信息
	GetIdcInfoByIdcName(idcName string) ([]IdcInfo, error)
}
