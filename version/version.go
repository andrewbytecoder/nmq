package version

import (
	"fmt"
	"runtime"
)

var (
	Name = "ncp"
	// Package is filled at linking time
	Package = "ncp/v1"

	// Version holds the complete version number. Filled in at linking time.
	Version = "1.0.0.1-beta+unknown"

	// Revision is filled with the VCS (e.g. git) revision being used to build
	// the program at linking time.
	Revision = ""

	// GoVersion is Go tree's version.
	GoVersion = runtime.Version()

	// version 表示当前程序的版本号
	version string
	// gitBranch 表示当前程序所基于的 Git 分支
	gitBranch string
	// gitTag 表示当前程序所基于的 Git 标签
	gitTag string
	// gitCommit 表示当前程序所基于的 Git 提交哈希
	gitCommit string
	// gitTreeState 表示当前 Git 仓库的状态
	gitTreeState string
	// buildDate 表示当前程序的构建日期
	buildDate string
)

// ConfigVersion is the current highest supported configuration version.
// This version is used by the main configuration as well as all plugins.
// Any configuration less than this version which has structural changes
// should migrate the configuration structures used by this version.
const ConfigVersion = 1

// VersionInfo 结构体用于存储版本信息
type VersionInfo struct {
	// Name 描述当前程序名称
	Name string `json:"name"`
	// Version 表示当前程序的版本号
	Version string `json:"version"`
	// GitBranch 表示当前程序所基于的 Git 分支
	GitBranch string `json:"gitBranch"`
	// GitTag 表示当前程序所基于的 Git 标签
	GitTag string `json:"gitTag"`
	// GitCommit 表示当前程序所基于的 Git 提交哈希
	GitCommit string `json:"gitCommit"`
	// GitTreeState 表示当前 Git 仓库的状态
	GitTreeState string `json:"gitTreeState"`
	// BuildDate 表示当前程序的构建日期
	BuildDate string `json:"buildDate"`
	// GoVersion 表示编译当前程序所使用的 Go 版本
	GoVersion string `json:"goVersion"`
	// Compiler 表示编译当前程序所使用的编译器
	Compiler string `json:"compiler"`
	// Platform 表示当前程序所运行的平台
	Platform string `json:"platform"`
}

// String 方法用于将 VersionInfo 结构体转换为字符串
func (info VersionInfo) String() string {
	return fmt.Sprintf("Version: %s, GitCommit: %s, GitBranch: %s, GitTag: %s, GitTreeState: %s, BuildDate: %s, GoVersion: %s, Compiler: %s, Platform: %s",
		info.Version, info.GitCommit, info.GitBranch, info.GitTag, info.GitTreeState, info.BuildDate, info.GoVersion, info.Compiler, info.Platform)
}

// GetVersion 函数用于获取当前程序的版本信息
func GetVersion() VersionInfo {
	return VersionInfo{
		Name:         Name,
		Version:      version,
		GitBranch:    gitBranch,
		GitTag:       gitTag,
		GitCommit:    gitCommit,
		GitTreeState: gitTreeState,
		BuildDate:    buildDate,
		GoVersion:    runtime.Version(),
		Compiler:     runtime.Compiler,
		Platform:     fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH),
	}
}
