package model

type DeployFileInfo struct {
	FileName    string `gorm:"column:file_name;primaryKey"`
	Version     string `gorm:"column:version;primaryKey"`
	FileType    string `gorm:"column:fileType;primaryKey"`
	ProductName string `gorm:"column:product_name;primaryKey"`
	URL         string `gorm:"column:url"`
	MD5         string `gorm:"column:md5"`
}

func (DeployFileInfo) TableName(namer Namer) string { return tableName(namer, "deploy_file_info") }

type IDeployFileInfoMng interface {

	// GetAllDeployFileInfo 获取小型化部署文件的状态
	// 返回值：DeployFileInfo切片和可能的错误
	GetAllDeployFileInfo() ([]DeployFileInfo, error)

	// GetDeployFileInfoByFilter 按照指定过滤条件获取小型化部署文件状态
	// 返回值：DeployFileInfo切片和可能的错误
	GetDeployFileInfoByFilter(filterMng *FilterMng) ([]DeployFileInfo, error)

	// SaveDeployFileInfo 保存部署文件状态
	// 返回值：可能的错误
	SaveDeployFileInfo(info []DeployFileInfo) error

	// DeleteDeployFileInfoByFilter 根据指定条件删除部署文件状态信息
	// 返回值：成功删除的行数和可能的错误
	DeleteDeployFileInfoByFilter(filterMng *FilterMng) (int64, error)
}
