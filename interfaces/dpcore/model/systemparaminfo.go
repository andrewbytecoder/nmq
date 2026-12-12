package model

type SystemParam struct {
	Code  string `gorm:"column:code;primaryKey"`
	Value string `gorm:"column:value"`
	State int    `gorm:"column:state"`
	Desc  string `gorm:"column:desc"`
}

func (SystemParam) TableName(namer Namer) string { return tableName(namer, "system_param") }

type ISystemParamMng interface {
	GetAllSystemParam() ([]SystemParam, error)
	SetSystemParams(s []SystemParam) error
	GetSystemParamByFilter(filterMng *FilterMng) ([]SystemParam, error)
}
