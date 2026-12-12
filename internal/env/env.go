package env

import (
	"strings"

	"github.com/spf13/viper"
)

var envConfig *EnvConfig = NewEnvConfig()

func GetEnvConfig() *EnvConfig {
	return envConfig
}

// EnvConfig 环境变量配置
// externalK8sType 外部k8s类型，如果为空说明是不是外接k8s类型，如果不为空存放具体外接k8s类型
// dpProxyHttpListenPort dp proxy http监听端口
// dpProxyHttpsListenPort dp proxy https监听端口
type EnvConfig struct {
	dpProxyHttpListenPort  string
	dpProxyHttpsListenPort string
	externalK8sType        string
	externalWorkNodeLabel  string
	dpPodNamespace         string
	dpPodName              string
}

func NewEnvConfig() *EnvConfig {
	// 使能环境变量读取
	viper.AutomaticEnv()
	// 兼容旧环境变量命名方式
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	// 将需要用到的默认配置设置到viper中
	SetDefaultEnv()
	// 创建实例并立即解析
	envCfg := &EnvConfig{
		externalK8sType:        "openshift",
		dpProxyHttpListenPort:  "",
		dpProxyHttpsListenPort: "",
	}

	envCfg.ParseConfig()

	return envCfg
}

func SetDefaultEnv() {
	// 当环境变量里面未设置的时候使用对应的默认值
	viper.SetDefault("dp.proxy.http.listen.port", "11090")
	viper.SetDefault("dp.proxy.https.listen.port", "11091")
	viper.SetDefault("external.k8s.type", "openshift")
	viper.SetDefault("external.work.node.label", "product=mcx")
	viper.SetDefault("dp.pod.namespace", "ysp-prod01")
	viper.SetDefault("dp.pod.name", "dp")
}

func (c *EnvConfig) ParseConfig() error {
	// 读取环境变量
	c.dpProxyHttpsListenPort = viper.GetString("dp.proxy.https.listen.port")
	c.dpProxyHttpListenPort = viper.GetString("dp.proxy.http.listen.port")
	c.externalK8sType = viper.GetString("external.k8s.type")
	c.externalWorkNodeLabel = viper.GetString("external.work.node.label")
	c.dpPodNamespace = viper.GetString("dp.pod.namespace")
	c.dpPodName = viper.GetString("dp.pod.name")
	return nil
}

func (c *EnvConfig) GetDpProxyHttpListenPort() string {
	return c.dpProxyHttpListenPort
}
func (c *EnvConfig) GetDpProxyHttpsListenPort() string {
	return c.dpProxyHttpsListenPort
}
func (c *EnvConfig) GetExternalK8sType() string {
	return c.externalK8sType
}

func (c *EnvConfig) GetExternalWorkNodeLabel() string {
	return c.externalWorkNodeLabel
}

func (c *EnvConfig) GetDpPodNamespace() string {
	return c.dpPodNamespace
}

func (c *EnvConfig) GetDpPodName() string {
	return c.dpPodName
}
