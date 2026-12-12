package model

type PkgFileInfo struct {
	NodeIP     string `gorm:"column:node_ip;primaryKey" json:"nodeIp"`
	FilePath   string `gorm:"column:file_path;primaryKey" json:"filePath"`
	FileName   string `gorm:"column:file_name;index" json:"fileName"`
	HostName   string `gorm:"column:host_name" json:"hostName"`
	FileSize   int64  `gorm:"column:file_size" json:"fileSize"`
	ModifiedAt int64  `gorm:"column:modified_at" json:"modifiedAt"`
	UpdatedAt  int64  `gorm:"column:updated_at" json:"updatedAt"`
}

func (PkgFileInfo) TableName(namer Namer) string { return tableName(namer, "pkg_file_info") }

type IPkgFileInfoMng interface {
	GetAllPkgFileInfo() ([]PkgFileInfo, error)
	GetPkgFileInfoByFileName(fileName string) ([]PkgFileInfo, error)
	ReplacePkgFileInfoByNode(nodeIP, hostName string, infos []PkgFileInfo) error
	SavePkgFileInfo(info *PkgFileInfo) error
	DeletePkgFileInfo(nodeIP, filePath string) error
}
