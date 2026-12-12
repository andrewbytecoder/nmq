package dpcore

import (
	"github.com/andrewbytecoder/nmq/pkg/helm"
)

type HelmClient interface {

	// Install 安装 Helm Chart 到 Kubernetes 集群
	// chartPath: Chart 路径
	// releaseName: 发布名称
	// values: 配置值（YAML 格式）
	// opts: 升级选项配置
	// 返回安装的 Release 信息和可能的错误
	Install(chartPath string, releaseName string, values []byte, opts helm.UpgradeOptions) (*helm.Release, error)

	// Upgrade 升级已存在的 Helm Release
	// chartPath: Chart 路径
	// releaseName: 发布名称
	// values: 配置值（YAML 格式）
	// opts: 升级选项配置
	// 返回升级后的 Release 信息和可能的错误
	Upgrade(chartPath string, releaseName string, values []byte, opts helm.UpgradeOptions) (*helm.Release, error)

	// Uninstall 卸载 Helm Release
	// releaseName: 要卸载的发布名称
	// opts: 卸载选项配置
	// 返回可能发生的错误
	Uninstall(releaseName string, opts helm.UninstallOptions) error

	// Get 获取 Helm Release 的信息
	// releaseName: 发布名称
	// opts: 获取选项配置
	// 返回 Release 信息和可能的错误
	Get(releaseName string, opts helm.GetOptions) (*helm.Release, error)

	// Template 渲染 Helm Chart 模板而不实际部署
	// chartPath: Chart 路径
	// releaseName: 发布名称
	// values: 配置值（YAML 格式）
	// opts: 升级选项配置
	// 返回渲染后的 Release 信息和可能的错误
	Template(chartPath string, releaseName string, values []byte, opts helm.UpgradeOptions) (*helm.Release, error)
}
