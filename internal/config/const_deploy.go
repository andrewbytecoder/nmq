package config

const (
	// DeployStartDeploy 开始部署
	// @Description 开始部署
	DeployStartDeploy = "Start to deploy"

	// DeployBeginCopyResource 开始同步资源文件到所有节点
	// @Description 开始同步资源文件到所有节点
	DeployBeginCopyResource = "Begin copy resource files"

	// DeployCopyResourceFinish 同步资源文件到所有节点完成
	// @Description 同步资源文件到所有节点完成
	DeployCopyResourceFinish = "Syncing resource files to all nodes finish"

	// DeployBeginPreAssignPort 开始分配端口
	// @Description 开始分配端口
	DeployBeginPreAssignPort = "Begin allocating ports"

	// DeployPreAssignPortFinish 分配端口完成
	// @Description 分配端口完成
	DeployPreAssignPortFinish = "Allocating ports finish"

	// DeployBeginPrePullImages 开始预拉取镜像
	// @Description 开始预拉取镜像
	DeployBeginPrePullImages = "Begin Prepulling images"

	// DeployPrePullImagesFinish 预拉取镜像完成
	// @Description 预拉取镜像完成
	DeployPrePullImagesFinish = "Prepulling images finish"

	// DeployVersionCheck 检查服务版本
	// @Description 检查服务版本
	DeployVersionCheck = "Checking service version"

	// DeployVersionCheckFail 版本适配器不匹配
	// @Description 版本适配器不匹配
	DeployVersionCheckFail = "Version-adapter is not matched"

	// DeployParseEnvArgs 解析服务的环境参数
	// @Description 解析服务的环境参数
	DeployParseEnvArgs = "Parsing the env arguments for service"

	// DeployPushImageFailed 推送镜像失败
	// @Description 推送镜像失败
	DeployPushImageFailed = "Push image failed"

	// DeployCanceledByFirstFailedPkg 由于第一个失败的包被取消
	// @Description 由于第一个失败的包被取消
	DeployCanceledByFirstFailedPkg = "Cancelled by first failed pkg"

	// DeployPushImageSucceed 推送镜像成功
	// @Description 推送镜像成功
	DeployPushImageSucceed = "Push image succeed"

	// DeployCopyTarSucceed 将tar文件复制到临时目录成功
	// @Description 将tar文件复制到临时目录成功
	DeployCopyTarSucceed = "Copy tar to tmp dir succeed"

	// DeployCopyTarFailed 将tar文件复制到临时目录失败
	// @Description 将tar文件复制到临时目录失败
	DeployCopyTarFailed = "Copy tar to tmp dir failed"

	// DeployGenYaml 生成Pod的yaml文件
	// @Description 生成Pod的yaml文件
	DeployGenYaml = "Generating yaml for the pod"

	// DeployApplyYaml 应用适用的yaml文件
	// @Description 应用适用的yaml文件
	DeployApplyYaml = "Applying applicable yaml"

	// DeployCallCpInterface 生成配置
	// @Description 生成配置
	DeployCallCpInterface = "Generator the config"

	// DeploySucceedOperation 操作成功
	// @Description 操作成功
	DeploySucceedOperation = "Succeed"

	// DeployInstalling 安装中
	// @Description 安装中
	DeployInstalling = "Installing..."

	// DeployStopByApplication 由于配置停止
	// @Description 由于配置停止
	DeployStopByApplication = "Stop by config"

	// DeployEndDeploy 部署结束
	// @Description 部署结束
	DeployEndDeploy = "End"

	// DeployBeginConfigContainerd 开始配置containerd
	// @Description 开始配置containerd
	DeployBeginConfigContainerd = "Begin config containerd"

	// DeployConfigContainerdSucceed 配置containerd成功
	// @Description 配置containerd成功
	DeployConfigContainerdSucceed = "Config containerd succeed"

	// DeployConfigContainerdFailed 配置containerd失败
	// @Description 配置containerd失败
	DeployConfigContainerdFailed = "Config containerd failed"

	// DeployBeginPushImages 开始推送镜像
	// @Description 开始推送镜像
	DeployBeginPushImages = "Begin push images"

	// DeployBeginLoadImageAfterDeployK8s 部署K8s后开始加载镜像
	// @Description 部署K8s后开始加载镜像
	DeployBeginLoadImageAfterDeployK8s = "Begin load image after deploy k8s"

	// DeployLoadImageAfterDeployK8sFinish 部署K8s后加载镜像完成
	// @Description 部署K8s后加载镜像完成
	DeployLoadImageAfterDeployK8sFinish = "Load image after deploy k8s finish"

	// DeployFailedOperation 操作失败
	// @Description 操作失败
	DeployFailedOperation = "StatusFailed"
)
