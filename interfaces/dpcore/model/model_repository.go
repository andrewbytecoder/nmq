package model

// IProductRepository 定义了产品信息仓库的接口
// 该接口聚合了产品信息管理和产品版本管理的功能
type IProductRepository interface {
	IProductInfoMng    // 产品信息管理接口
	IProductVersionMng // 产品版本管理接口
	IProductPkgInfoMng // 产品包信息管理接口
	IExtendMenuMng     // 产品扩展功能开关
}

// DeployRepository 定义了部署信息仓库的接口
// 该接口聚合了部署IP信息管理和部署端口管理的功能
type DeployRepository interface {
	IDeployIpInfoMng    // 部署IP信息管理接口
	IDeployPortMng      // 部署端口管理接口
	IDeployMicroPortMng // 小型化部署端口管理接口
	IDeployFileInfoMng  // 部署文件信息管理接口
}

// OptInfoRepository 定义了操作相关信息仓库的接口
type OptInfoRepository interface {
	IOperateLogMng // 操作日志管理接口
	ISystemParamMng
}

type ConfigRepository interface {
	IConfigRegMng
	IConfigDataMng
}
