package model

// ImagePublishCheckpoint records a successfully published image archive. The
// digest keeps a newly uploaded archive with the same name from being skipped.
type ImagePublishCheckpoint struct {
	ProductID   string `gorm:"column:product_id;primaryKey;type:varchar(255)" json:"productId"`
	ArchivePath string `gorm:"column:archive_path;primaryKey;type:varchar(1024)" json:"archivePath"`
	Digest      string `gorm:"column:digest;primaryKey;type:varchar(64)" json:"digest"`
	Registry    string `gorm:"column:registry;primaryKey;type:varchar(255)" json:"registry"`
	ProductName string `gorm:"column:product_name;type:varchar(255)" json:"productName"`
	ProductType string `gorm:"column:product_type;type:varchar(255)" json:"productType"`
	RemotePath  string `gorm:"column:remote_path;type:varchar(2048)" json:"remotePath"`
	PublishedAt int64  `gorm:"column:published_at" json:"publishedAt"`
}

func (ImagePublishCheckpoint) TableName(namer Namer) string {
	return tableName(namer, "image_publish_checkpoint")
}

type IImagePublishCheckpointMng interface {
	GetImagePublishCheckpointByFilter(filterMng *FilterMng) ([]ImagePublishCheckpoint, error)
	SaveImagePublishCheckpoint(checkpoint *ImagePublishCheckpoint) error
	DeleteImagePublishCheckpointByFilter(filterMng *FilterMng) (int64, error)
}
