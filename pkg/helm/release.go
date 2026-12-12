// package helm 提供了Helm发布管理相关的数据结构和功能
package helm

import "time"

// 定义发布状态常量
const (
	// StatusUnknown 表示发布处于不确定状态
	StatusUnknown Status = "unknown"
	// StatusDeployed 表示发布已成功部署到Kubernetes
	StatusDeployed Status = "deployed"
	// StatusUninstalled 表示发布已从Kubernetes卸载
	StatusUninstalled Status = "uninstalled"
	// StatusSuperseded 表示此发布对象已过时，存在更新的版本
	StatusSuperseded Status = "superseded"
	// StatusFailed 表示发布部署失败
	StatusFailed Status = "failed"
	// StatusUninstalling 表示正在执行卸载操作
	StatusUninstalling Status = "uninstalling"
	// StatusPendingInstall 表示正在执行安装操作
	StatusPendingInstall Status = "pending-install"
	// StatusPendingUpgrade 表示正在执行升级操作
	StatusPendingUpgrade Status = "pending-upgrade"
	// StatusPendingRollback 表示正在执行回滚操作
	StatusPendingRollback Status = "pending-rollback"
)

// Release 描述了一个通用的chart部署
// @Description Release包含了Helm发布的所有相关信息
type Release struct {
	Name      string                 // 发布名称
	Namespace string                 // 部署的命名空间
	Chart     *Chart                 // 发布使用的Chart信息
	Info      *Info                  // 发布的元数据信息
	Values    map[string]interface{} // 部署时使用的值配置
	Manifest  string                 // 生成的Kubernetes资源清单
	Version   int                    // 发布版本号
}

// Info 保存chart部署的元数据
// @Description Info包含了发布的时间、描述和状态等信息
type Info struct {
	LastDeployed time.Time // 最后部署时间
	Description  string    // 发布描述信息
	Status       Status    // 发布当前状态
}

// Chart 描述发布所使用的chart
// @Description Chart包含了chart的基本信息和模板文件
type Chart struct {
	Name       string  // Chart名称
	Version    string  // Chart版本
	AppVersion string  // 应用版本
	Values     Values  // Chart默认值
	Templates  []*File // Chart模板文件列表
}

// File 表示一个名称/值对形式的文件
// @Description File代表chart中的一个文件，名称是相对于chart根目录的相对路径
type File struct {
	Name string // 文件名（相对路径）
	Data []byte // 文件数据
}

// Status 表示发布的状态
// @Description Status是发布状态的字符串表示
type Status string

// AllowsUpgrade 返回当前状态是否允许发布升级
// @Description 只有当状态为StatusDeployed时才允许升级
// @Return bool 如果允许升级返回true，否则返回false
func (s Status) AllowsUpgrade() bool {
	return s == StatusDeployed
}

// String 将Status转换为字符串
// @Description 实现Stringer接口，返回Status的字符串表示
// @Return string Status的字符串值
func (s Status) String() string {
	return string(s)
}
