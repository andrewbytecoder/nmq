package dpcore

import (
	"context"
	"errors"
)

var ErrOnlinePlatformUninstall = errors.New("YsP platform must be uninstalled with the offline ncpctl workflow, /home/ncp/bin/ncpctl uninstall k8s")

const (
	ProgressStatusRunning   = 1
	ProgressStatusCompleted = 2
	ProgressStatusFailed    = 3
)

type ProgressResponse struct {
	TaskId          string         `json:"taskId"`                // 任务ID
	TotalSteps      int            `json:"totalSteps,omitempty"`  // 总步骤数
	CurrentStep     int            `json:"currentStep,omitempty"` // 当前步骤
	ProgressPercent int            `json:"progressPercent"`       // 进度百分百
	FinishTimeStamp int64          `json:"finishTimeStamp"`       // 完成时间
	StartTimeStamp  int64          `json:"startTimeStamp"`        // 任务开始时间
	Status          int            `json:"status"`                // 任务状态，1=进行中 2=已完成 3=失败
	ProgressInfo    []ProgressInfo `json:"progressInfo"`          // 步骤信息
}

type ProgressInfo struct {
	StepName       string `json:"stepName"`       // 步骤名称
	Detail         string `json:"detail"`         // 处理细节
	Status         int    `json:"status"`         // 步骤状态，1=进行中 2=已完成 3=失败
	StartTimeStamp int64  `json:"startTimeStamp"` // 步骤开始时间
	EndTimeStamp   int64  `json:"endTimeStamp"`   // 步骤结束时间
	// Reason         string `json:"reason,omitempty"` // 失败原因
	CurrentVersion string `json:"CurrentVersion,omitempty"`
	NewVersion     string `json:"newVersion,omitempty"`
}

const (
	PlatformInstallStatusNotInstalled = "not_installed"
	PlatformInstallStatusRunning      = "running"
	PlatformInstallStatusSucceeded    = "succeeded"
	PlatformInstallStatusFailed       = "failed"
)

type PlatformInstallComponentStatus struct {
	Component       string `json:"component"`
	Status          string `json:"status"`
	Progress        int    `json:"progress"`
	OverallProgress int    `json:"overallProgress"`
	Detail          string `json:"detail"`
	SessionID       string `json:"sessionId,omitempty"`
	UpdatedAt       int64  `json:"updatedAt"`
}

type PlatformInstallStatus struct {
	Kubernetes PlatformInstallComponentStatus `json:"kubernetes"`
	Harbor     PlatformInstallComponentStatus `json:"harbor"`
}

type IPlatformInstallStatusProvider interface {
	GetPlatformInstallStatus() (PlatformInstallStatus, error)
}

type PkgHandlerType int

const (
	PkgHandlerTypeUnzip PkgHandlerType = iota
	PkgHandlerTypeZip
	PkgHandlerTypeCopy
	PkgHandlerTypeDelete
)

type IPkgHandlerOptions interface {
	SetPkgSourcePath(pkgSourcePath string) IPkgHandlerOptions
	SetPkgDestPath(pkgDestPath string) IPkgHandlerOptions
	SetPkgName(pkgName string) IPkgHandlerOptions
	SetDecompressDir(decompressDir string) IPkgHandlerOptions
	SetType(pkgHandlerType PkgHandlerType) IPkgHandlerOptions
	GetType() PkgHandlerType
}

type IPkgHandler interface {
	// GetPkgHandlerOptions 获取包处理器
	GetPkgHandlerOptions() IPkgHandlerOptions
	// AddPkgHandlerByTaskId 添加包处理器
	AddPkgHandlerByTaskId(sessionId string, pkgHandler IPkgHandlerOptions) error
}

type IDeployHandler interface {
	// GetDeployTaskIdByProductId 获取部署任务ID
	GetDeployTaskIdByProductId(productId string) (string, error)
	// AddDeployByTaskId 添加部署任务
	AddDeployByTaskId(taskId string) error
	// ReportPlatformInstallProgress maps installer callbacks into the active
	// YsP deployment task's frontend-visible progress range.
	ReportPlatformInstallProgress(component, sessionID, progress, detail string) error
	SyncPlatformVIPSettings(ctx context.Context) error
}

type IServiceHandlerOptions interface {
	SetProductId(productId string) IServiceHandlerOptions
	SetUpgradeVersion(upgradeVersion string) IServiceHandlerOptions
	SetPodIds(podIds []int) IServiceHandlerOptions
	GetProductId() string
	GetUpgradeVersion() string
	GetPodIds() []int
}

type IUpgradeHandler interface {
	GetUpgradeHandlerOptions() IServiceHandlerOptions
	GetUpgradeIdByProductId(productId string) (string, error)
	AddUpgradeByTaskId(taskId string, options IServiceHandlerOptions) error
}

type IRollbackHandler interface {
	GetRollbackHandlerOptions() IServiceHandlerOptions
	GetRollbackIdByProductId(productId string) (string, error)
	AddRollbackByTaskId(taskId string, options IServiceHandlerOptions) error
}

type IDeployMicroPlat interface {
	GetMicroPlatTaskIdByPath(path string) string
	AddMicroPlatByTaskId(taskId string, path string) error
}

type IProgressDetails interface {
	GetProgress() int
	GetDoing() ProgressInfo
	GetDetails() map[string]ProgressInfo
	GetStatus() string
	GetStartTimeStamp() int64
	GetEndTimeStamp() int64
	GetUpgradeFlow() map[int]int
}

type IClusterMng interface {
	ChangeAllRemoterHostName() error
}

type IUninstaller interface {
	UninstallProductByProductId(productId string) error
}

type IDeploy interface {
	IServiceOperator
	IClusterMng
	IPkgHandler
	IDeployHandler
	IDeployMicroPlat
	IUninstaller
	IUpgradeHandler
	IRollbackHandler
	// GetProgressDetailsByTaskId 获取包处理器进度
	GetProgressDetailsByTaskId(taskId string) (IProgressDetails, error)
	// StartTask 启动任务
	StartTask(taskId string) error
	// StopTask 停止任务
	StopTask(taskId string) error
	SyncPortInfo() error
}
