package config

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
)

var (
	globalConfig   Config
	platConfig     PlatConfig
	platConfigPath string
	// 一些有默认配置的字段
	peerIngressHTTPSPort        = 12183
	ownerIdcName         string = "dc1"
)

// init set default config values
func init() {
	globalConfig = Config{
		ConfigIdGenStrategy: ConfigIdAutoIncrement.String(),
		ConfigIdLayout:      DefaultConfigIdLayout(),
		Captcha: Captcha{
			Type:               CaptchaTypeDigit,
			KeyLong:            6,
			ImgWidth:           150,
			ImgHeight:          40,
			OpenCaptcha:        0,
			OpenCaptchaTimeOut: 60,
		},
		Database: DatabaseConfig{
			Type:                 "sqlite",
			TablePrefix:          DefaultDatabaseTablePrefix,
			TableSeparator:       DefaultDatabaseTableSeparator,
			Path:                 "data/dpcore.db",
			Host:                 "127.0.0.1",
			Port:                 3306,
			Name:                 "db",
			User:                 "root",
			Password:             "123456",
			OperationLogMaxCount: DefaultOperationLogMaxCount,
		},
	}
}

const (
	// DeployModeSingleTo2A 单机变双活
	DeployModeSingleTo2A int = iota // 默认连接 dp = 0
	// DeployMode2Active 直接安装双活
	DeployMode2Active // 连接inspect = 1
	DeployModeSingle  // 连接inspect = 1
)

//go:generate stringer -type=RuntimeEnvType -linecomment
type RuntimeEnvType int

const (
	RuntimeEnvDocker RuntimeEnvType = iota // docker
	RuntimeEnvK8s                          // k8s
	RuntimeEnvHost                         // host
)

// config file > command > env > default ==  Config 覆盖优先级，config file > command > env >  default

type Config struct {
	Network NMQNetworkConfig `mapstructure:"network" yaml:"network"`
	// 0, 单机变双活， 1， 直接安装双活
	DeployMode          int            `mapstructure:"deploy_mode"`
	WebType             string         `mapstructure:"web_type"`
	RuntimeEnv          string         `mapstructure:"runtime_env"` // docker k8s host
	Timezone            Timezone       `mapstructure:"timezone"`
	Address             string         `mapstructure:"address"`
	Server              ServerCfg      `mapstructure:"server"`
	ConfigIdGenStrategy string         `mapstructure:"config_id_strategy"`
	ConfigIdLayout      ConfigIdLayout `mapstructure:"config_id_layout"`
	Remoter             RemoterConfig  `mapstructure:"remoter"`

	DP         HttpHostConfig   `mapstructure:"dp"`
	Inspect    HttpHostConfig   `mapstructure:"inspect"`
	Etcd       HttpHostConfig   `mapstructure:"etcd"`
	Captcha    Captcha          `mapstructure:"captcha"` // 验证码
	JWT        JWT              `mapstructure:"jwt"`     // JWT 配置
	AppInfo    AppInfo          `mapstructure:"app_info"`
	Pkg        PkgConfig        `mapstructure:"pkg"`
	Database   DatabaseConfig   `mapstructure:"database"`
	GoFdClient GoFdClientConfig `mapstructure:"gofd_client"`
	MicroPlat  MicroPlatConfig  `mapstructure:"micro_plat"`
	WP         HttpHostConfig   `mapstructure:"wp"`
	LLF        LLFConfig        `mapstructure:"llf"`
	// PlatConfig 控制是否使能平台(plat)配置加载
	PlatConfig PlatConfigSettings `mapstructure:"plat_config"`
	// DPConfig controls Kubernetes deployment-detail rendering.
	DPConfig DPConfigSettings `mapstructure:"dp_config"`
	// RuntimeSync controls single-IDC topology/runtime notifications.
	RuntimeSync RuntimeSyncConfig `mapstructure:"runtime_sync"`
}

type RuntimeSyncConfig struct {
	Enable          *bool  `mapstructure:"enable" json:"enable" yaml:"enable"`
	KafkaTopic      string `mapstructure:"kafka_topic" json:"kafka_topic" yaml:"kafka_topic"`
	TimeoutSeconds  int    `mapstructure:"timeout_seconds" json:"timeout_seconds" yaml:"timeout_seconds"`
	RetryCount      int    `mapstructure:"retry_count" json:"retry_count" yaml:"retry_count"`
	CPSyncPath      string `mapstructure:"cp_sync_path" json:"cp_sync_path" yaml:"cp_sync_path"`
	DeployResultTTL int64  `mapstructure:"deploy_result_ttl_seconds" json:"deploy_result_ttl_seconds" yaml:"deploy_result_ttl_seconds"`
}

func GetRuntimeSyncConfig() RuntimeSyncConfig {
	cfg := globalConfig.RuntimeSync
	if cfg.KafkaTopic == "" {
		cfg.KafkaTopic = "p2p.dp_change_notify"
	}
	if cfg.TimeoutSeconds <= 0 {
		cfg.TimeoutSeconds = 10
	}
	if cfg.RetryCount <= 0 {
		cfg.RetryCount = 2
	}
	if cfg.CPSyncPath == "" {
		cfg.CPSyncPath = "/cps/gui/sig/web/deploy/syncData"
	}
	if cfg.DeployResultTTL <= 0 {
		cfg.DeployResultTTL = 10
	}
	return cfg
}

func IsRuntimeSyncEnabled() bool {
	enabled := globalConfig.RuntimeSync.Enable
	return enabled == nil || *enabled
}

// PlatConfigSettings 控制平台配置相关行为的开关
type PlatConfigSettings struct {
	// EnablePlatConfig 控制是否加载并启用挂载在 workDir 下的平台配置(config.yaml)。
	// 使用指针以便区分“未配置(默认开启)”与“显式关闭(false)”。
	EnablePlatConfig *bool `mapstructure:"enable_plat_config"`
}

// DPConfigSettings overrides package-level deployment settings for Kubernetes.
type DPConfigSettings struct {
	Type          string                  `mapstructure:"type" json:"type" yaml:"type"`
	ImagesManager ImagesManagerConfig     `mapstructure:"images_manager" json:"images_manager" yaml:"images_manager"`
	NAD           NetworkAttachmentDefine `mapstructure:"nad" json:"nad" yaml:"nad"`
}

// ImagesManagerConfig controls whether and how image repository prefixes are applied.
type ImagesManagerConfig struct {
	AddPrefix bool   `mapstructure:"add_prefix" json:"add_prefix" yaml:"add_prefix"`
	Prefix    string `mapstructure:"prefix" json:"prefix" yaml:"prefix"`
}

type NetworkAttachmentDefine struct {
	Enable bool `mapstructure:"enable" json:"enable" yaml:"enable"`
}

// IsPlatConfigEnabled 返回是否使能平台配置。
// 当配置项中未显式设置 enable_plat_config 时，默认开启（保持历史行为：始终尝试加载平台配置）；
// 仅当显式配置为 false 时才关闭平台配置加载。
func IsPlatConfigEnabled() bool {
	v := globalConfig.PlatConfig.EnablePlatConfig
	if v == nil {
		return true
	}
	return *v
}

// EnsureWorkDirs creates the relative working directories declared in the package
// configuration (and other runtime sub-directories) under workDir.
//
// This lets ncp bootstrap on first start even when the deployment archive has not
// materialized these folders yet, instead of failing later at use time with errors
// such as "read dir error: open .../tmp_pkg: no such file or directory". Each call
// is idempotent (os.MkdirAll is a no-op when the directory already exists).
func EnsureWorkDirs(workDir string) error {
	if workDir == "" {
		// 退化到当前工作目录，避免把相对目录创建到意料之外的位置
		workDir = "."
	}
	dirs := []string{
		GetTmpDir(),     // tmp_pkg
		GetTarTempDir(), // tarTemp
		GetPkgDir(),     // packages
	}
	for _, rel := range dirs {
		if rel == "" {
			continue
		}
		target := filepath.Join(workDir, rel)
		if err := os.MkdirAll(target, 0o755); err != nil {
			return fmt.Errorf("create work dir %q: %w", target, err)
		}
	}
	return nil
}

// HttpHostConfig represents the DP HTTP configuration
// @Description DP HTTP configuration settings
type HttpHostConfig struct {
	Address string `mapstructure:"address" yaml:"address"`
	Port    int    `mapstructure:"port" yaml:"port"`
}

type ServerCfg struct {
	HTTP  HttpHostConfig `mapstructure:"http"`
	HTTPS HttpHostConfig `mapstructure:"https"`
	Webui HttpHostConfig `mapstructure:"webui"`
}

func GetConfig() *Config {
	return &globalConfig
}

func GetDPConfig() *DPConfigSettings {
	return &globalConfig.DPConfig
}

// GetRuntimeEnv 获取当前运行环境
func GetRuntimeEnv() string {
	return globalConfig.RuntimeEnv
}

func IsKubernetesRuntime() bool {
	return IsKubernetesRuntimeEnv(globalConfig.RuntimeEnv)
}

func IsKubernetesRuntimeEnv(value string) bool {
	return value == RuntimeEnvK8s.String() || value == RuntimeEnvHost.String()
}

func CanInstallHostServices() bool {
	return globalConfig.RuntimeEnv == RuntimeEnvHost.String() || globalConfig.RuntimeEnv == RuntimeEnvDocker.String()
}

func GetCaptcha() *Captcha {
	return &globalConfig.Captcha
}

func GetAppInfo() *AppInfo {
	return &globalConfig.AppInfo
}

// GetDpHttPort 获取DP服务的HTTP端口。内部端口
func GetDpHttPort() int {
	return globalConfig.Server.HTTP.Port
}

func GetWpAddress() string {
	return globalConfig.WP.Address
}

func GetWpPort() int {
	return globalConfig.WP.Port
}

func SetWpPort(port int) {
	globalConfig.WP.Port = port
}

func SetWpAddress(address string) {
	globalConfig.WP.Address = address
}

// GetDpAddress 获取DP服务的HTTP地址。
// 如果全局配置 globalConfig 中 DP.HTTP.Address 字段为空，则返回默认地址 "127.0.0.1"；
// 否则返回配置中指定的地址。
// 注意：此函数在访问和修改 globalConfig 时使用了互斥锁 mutex 进行保护，
// 以确保在多线程环境下配置的安全性。
func GetDpAddress() string {
	if globalConfig.DP.Address == "" {
		// 如果没有配置任何地址就使用默认的 127.0.0.1地址
		return "127.0.0.1"
	} else {
		return globalConfig.DP.Address
	}
}

func GetAddressByType() string {
	return globalConfig.DP.Address
}

func GetWebHttpAddress() string {
	return net.JoinHostPort(globalConfig.Server.Webui.Address, strconv.Itoa(globalConfig.Server.Webui.Port))
}

func GetInspectPort() int {
	return globalConfig.Inspect.Port
}

func GetDeployMode() int {
	return globalConfig.DeployMode
}

func GetPeerIngressHTTPSPort() int {
	return peerIngressHTTPSPort
}

func GetOwnerIdcName() string {
	if IsPlatConfigEnabled() {
		if localIdcName := GetPlatConfig().GetLocalIdcName(); localIdcName != "" {
			return localIdcName
		}
	}
	return ownerIdcName
}
func SetOwnerIdcName(idcName string) {
	ownerIdcName = idcName
}

func GetHttpScheme() string {
	return "http"
}

func GetHttpsScheme() string {
	return "https"
}

func GetDpUrlPrefix() string {
	return "/dp/api"
}

func GetDatabase() *DatabaseConfig {
	return &globalConfig.Database
}

func GetAddress() string {
	return globalConfig.Address
}

func GetWebType() string {
	return globalConfig.WebType
}

// GetGlobalConfig is retained for NMQ's network configuration helpers.
func GetGlobalConfig() *Config { return GetConfig() }

// SetGlobalConfig replaces the process configuration during startup and tests.
func SetGlobalConfig(cfg Config) { globalConfig = cfg }
