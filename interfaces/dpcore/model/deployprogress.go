package model

type DeployTaskState struct {
	TaskID          string `gorm:"column:task_id;primaryKey;size:64" json:"taskId"`
	ProductID       string `gorm:"column:product_id;type:text" json:"product_id"`
	ProgressJsonStr string `gorm:"column:progress_json_str;type:text" json:"progressJsonStr"`
}

func (DeployTaskState) TableName(namer Namer) string {
	return tableName(namer, "deploy_task_state_info")
}

type IDeployTaskStateHistory interface {
	// GetTaskStates 获取部署等相关任务状态信息
	// 返回值：部署状态信息和可能的错误
	GetTaskStates() ([]DeployTaskState, error)

	SaveTaskState(info interface{}) error

	GetTaskStateByFilter(filterMng *FilterMng) ([]DeployTaskState, error)
}
