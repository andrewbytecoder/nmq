package model

// ExtendMenu stores the per-product feature switches used by the YsP UI.
type ExtendMenu struct {
	ProductID string `gorm:"column:product_id;primaryKey" json:"productId"`
	AlpStatus string `gorm:"column:alp_status;not null;default:0" json:"alpStatus"`
	MoStatus  string `gorm:"column:mo_status;not null;default:0" json:"moStatus"`
}

func (ExtendMenu) TableName(namer Namer) string { return tableName(namer, "extend_menu") }

type IExtendMenuMng interface {
	GetAllExtendMenus() ([]ExtendMenu, error)
	SaveExtendMenu(menu *ExtendMenu) error
}
