package model

// CertInfoPriKey 证书信息表的复合主键结构
type CertInfoPriKey struct {
	ProductID string `gorm:"column:product_id;primaryKey;not null" json:"product_id"` // 产品ID，作为联合主键的一部分，不能为空
	FileName  string `gorm:"column:file_name;primaryKey;not null" json:"file_name"`   // 文件名，作为联合主键的一部分，不能为空
}

// CertInfo 代表 cert_info 表，存储证书相关信息
type CertInfo struct {
	CertInfoPriKey // 嵌入复合主键

	MD5             string `gorm:"column:md5" json:"md5,omitempty"`                           // 证书文件的MD5校验值
	ExpireTimestamp int64  `gorm:"column:expire_timestamp" json:"expire_timestamp,omitempty"` // 证书过期时间戳
}

// TableName 重写默认表名设置
func (CertInfo) TableName(namer Namer) string {
	return tableName(namer, "cert_info")
}

// ICerInfoMng 证书信息管理接口，定义了对证书信息的操作方法
type ICerInfoMng interface {

	// GetAllCertInfo 获取所有证书信息
	// 返回值: CertInfo 切片和可能的错误
	GetAllCertInfo() ([]CertInfo, error)

	// SaveCertInfoSlice 保存证书信息
	// 成功：nil, 失败：error错误
	SaveCertInfoSlice(infos []CertInfo) error

	// DeleteCertInfoByProductID 入参产品的productID
	// 成功：nil, 失败：error错误
	DeleteCertInfoByProductID(productID string) error
}
