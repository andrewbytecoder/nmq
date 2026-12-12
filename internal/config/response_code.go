package config

// 定义具体的响应码
const (
	// StatusSuccess 操作成功
	// @Description 操作成功
	StatusSuccess int = 0

	// 系统错误 预留 [100, 200)

	// 预留 容易引起误解， http 200是正常code [200, 300)

	// 资源访问  [300, 400) 内部资源不存在

	// StatusGetInfoFailed 后端获取数据信息异常导致失败
	// @Description 后端获取数据信息异常导致失败
	StatusGetInfoFailed int = 301

	// StatusSaveInfoFailed 环境配置校验不通过，hostName/internalIp/externalIp不能重复，且名称需要符合规范
	// @Description 环境配置校验不通过，hostName/internalIp/externalIp不能重复，且名称需要符合规范
	StatusSaveInfoFailed int = 302

	// StatusSearchInfoFailed 搜索信息失败
	// @Description 搜索信息失败
	StatusSearchInfoFailed int = 303

	// StatusResourceUriNotFound
	// @Description 资源访问  uri 不存在
	StatusResourceUriNotFound int = 304

	// StatusResourceUriRuntimeNotSupport resource_uri_runtime_not_support
	// @Description 在该运行环境中，不支持该资源访问
	StatusResourceUriRuntimeNotSupport int = 305

	// StatusFindFileFailed 查找文件失败
	// @Description 查找文件失败
	StatusFindFileFailed int = 306
	// StatusCreateFileFailed 创建文件失败
	// @Description 创建文件失败
	StatusCreateFileFailed int = 307
	// StatusUpdateFileFailed 更新文件失败
	// @Description 更新文件失败
	StatusUpdateFileFailed int = 308
	// StatusDeleteFileFailed 删除文件失败
	// @Description 删除文件失败
	StatusDeleteFileFailed int = 309
	// StatusGetFileFailed 获取文件失败
	// @Description 获取文件失败
	StatusGetFileFailed int = 310
	// StatusGetFileContentFailed 获取文件内容失败
	// @Description 获取文件内容失败
	StatusGetFileContentFailed int = 311
	// StatusCrateDirFailed 创建文件夹失败
	// @Description 创建文件夹失败
	StatusCrateDirFailed int = 312
	// StatusUntarFileFailed 解压文件失败
	// @Description 解压文件失败
	StatusUntarFileFailed int = 313

	// StatusInvalidRequest 请求参数错误
	// @Description 请求参数错误
	StatusInvalidRequest int = 316

	// StatusDbCreateTableFailed 数据库操作失败
	// @Description 数据库操作失败
	StatusDbCreateTableFailed int = 350

	// StatusDbInsertFailed 数据库插入操作失败
	// @Description 数据库插入操作失败
	StatusDbInsertFailed int = 351

	// StatusDbUpdateFailed 数据库更新操作失败
	// @Description 数据库更新操作失败
	StatusDbUpdateFailed int = 352

	// StatusDbDeleteFailed 数据库删除操作失败
	// @Description 数据库删除操作失败
	StatusDbDeleteFailed int = 353

	// StatusDbQueryFailed 数据库查询操作失败
	// @Description 数据库查询操作失败
	StatusDbQueryFailed int = 354

	// StatusDbReadFailed 数据库读取操作失败
	// @Description 存储数据失败
	StatusDbReadFailed int = 355

	// StatusDbWriteFailed 数据库写入操作失败
	// @Description 存储数据失败
	StatusDbWriteFailed int = 356

	// StatusDbSaveFailed 存储数据失败
	// @Description 存储数据失败
	StatusDbSaveFailed int = 357

	// 请求信息 [400, 500)

	// StatusRequestErr 搜索信息失败
	// @Description 请求信息 [400, 500)
	StatusRequestErr int = 400

	// StatusQueryErr 请求信息
	// @Description 请求信息 [400, 500)]
	StatusQueryErr int = 408

	// StatusBodyErr body参数错误
	// @Description 请求信息 [400, 500)
	StatusBodyErr int = 409

	// StatusParamError 参数错误
	// @Description 参数错误
	StatusParamError int = 999

	// StatusFormErr form参数错误
	// @Description form表单错误
	StatusFormErr int = 411

	// 下发的数据有问题

	// StatusPostDataErr 下发的数据有问题
	// @Description 下发的数据有问题
	StatusPostDataErr int = 430

	// StatusDeployFailed 服务部署失败
	// @Description 部署服务失败
	StatusDeployFailed int = 450

	// 服务端内部错误  [500, 600)

	// StatusInternalErr 内部错误
	StatusInternalErr int = 500

	// StatusAppNotRunning deploy_app.sh返回80，表示kubectl apply了，但是服务一直起不来，就会返回80
	// @Description deploy_app.sh返回80，表示kubectl apply了，但是服务一直起不来，就会返回80
	StatusAppNotRunning int = 80

	// StatusServiceDeploying 有一键部署或升级回退任务正在执行
	// @Description 有一键部署或升级回退任务正在执行
	StatusServiceDeploying int = 410

	// VersionCheckFailed 版本校验失败
	// @Description 版本校验失败
	VersionCheckFailed int = 412

	// RollbackServiceFail 服务版本回退失败
	// @Description 服务版本回退失败
	RollbackServiceFail int = 705

	// QueryUpgradeStatusFail 查询升级状态失败
	// @Description 查询升级状态失败
	QueryUpgradeStatusFail int = 706

	// 其他错误

	// StatusFailed 其他错误
	// @Description 其他错误
	StatusFailed int = 991

	// DownloadFileFailed 文件下载失败（用于导出拓扑图，日志下载等地方）
	// @Description 文件下载失败（用于导出拓扑图，日志下载等地方）
	DownloadFileFailed int = 992

	// SshConnectFail 远程ssh连接失败
	// @Description 远程ssh连接失败
	SshConnectFail int = 994

	// UndefinedError 未定义错误
	// @Description 未定义错误
	UndefinedError int = 995

	// Unknown 未知错误
	// @Description 未知错误
	Unknown int = 996
)
