package config

import (
	"fmt"
	"reflect"
	"runtime"
	"strconv"

	"github.com/andrewbytecoder/nmq/internal/env"
	"github.com/andrewbytecoder/nmq/pkg/convert"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

// getConfigName 从文件路径中提取配置名称（不含扩展名）

// ParseConfig parses the configuration from a YAML file
// @Description Parses the configuration from a YAML file
// @Return error 如果解析失败，返回错误信息
func (config *Config) ParseConfig() error {
	parsedConfig, err := convert.ParseConfig[Config]()
	if err != nil {
		return fmt.Errorf("error parsing config: %v", err)
	}
	// If ReadInConfig succeeded but Unmarshal yielded zero values, it almost always means:
	// - viper read the wrong YAML file (e.g. kubeconfig), or
	// - YAML key layout doesn't match Config's mapstructure tags.
	// Fail fast with actionable diagnostics instead of silently running with defaults.
	if reflect.DeepEqual(parsedConfig, Config{}) {
		used := viper.ConfigFileUsed()
		settings := viper.AllSettings()
		return fmt.Errorf("config is empty after unmarshal (configFileUsed=%q, topLevelKeys=%d): check that --config.file points to the expected YAML and keys match Config mapstructure tags", used, len(settings))
	}
	if err := normalizeConfigIdSettings(&parsedConfig); err != nil {
		return err
	}
	if _, err := parsedConfig.Database.EffectiveTablePrefix(); err != nil {
		return err
	}

	// 这里赋值会导致内部指针指向的数据丢失
	*config = parsedConfig

	fmt.Printf("dp.proxy.https.listen.port: %s\n", env.GetEnvConfig().GetDpProxyHttpsListenPort())
	fmt.Printf("external.k8s.type: %s\n", env.GetEnvConfig().GetExternalK8sType())

	// 如果配置没有配置的情况下使用环境变量中的默认值
	if config.Server.HTTP.Port == 0 {
		httpPort, err := strconv.Atoi(env.GetEnvConfig().GetDpProxyHttpListenPort())
		if err != nil {
			return fmt.Errorf("error parsing http port: %v", err)
		}
		config.Server.HTTP.Port = httpPort
	}
	if config.Server.HTTPS.Port == 0 {
		httpsPort, err := strconv.Atoi(env.GetEnvConfig().GetDpProxyHttpsListenPort())
		if err != nil {
			return fmt.Errorf("error parsing https port: %v", err)
		}
		config.Server.HTTPS.Port = httpsPort
	}
	// 调试过程中默认默认环境是小型化模式
	if config.RuntimeEnv == "" {
		config.RuntimeEnv = RuntimeEnvDocker.String()
	}

	// Windows 本机调试时若未显式配置端口，使用约定默认值；
	// 若已在 YAML 中配置（非 0），则尊重配置值，不再覆盖。
	if runtime.GOOS == "windows" && config.Server.HTTP.Port == 0 {
		config.Server.HTTP.Port = 11090
	}
	if runtime.GOOS == "windows" && config.Server.HTTPS.Port == 0 {
		config.Server.HTTPS.Port = 11091
	}

	return nil
}

func ReloadConfig(log *zap.Logger) error {
	cfg := GetConfig()
	newCfg := &Config{}
	// load the yaml config file info
	err := viper.ReadInConfig()
	if err != nil {
		return fmt.Errorf("error reading config file: %v", err)
	}

	// 将配置文件绑定到结构体
	if err := viper.Unmarshal(newCfg); err != nil {
		return fmt.Errorf("error unmarshalling config: %v", err)
	}
	if err := normalizeConfigIdSettings(newCfg); err != nil {
		return err
	}
	cfg.Remoter = newCfg.Remoter
	cfg.PlatConfig = newCfg.PlatConfig
	cfg.DPConfig = newCfg.DPConfig
	cfg.ConfigIdGenStrategy = newCfg.ConfigIdGenStrategy

	if newCfg.DP.Port != cfg.DP.Port {
		log.Info("DP.Port changed", zap.Int("DP.Port", newCfg.DP.Port))
		cfg.DP.Port = newCfg.DP.Port
	}

	if newCfg.DP.Address != cfg.DP.Address {
		log.Info("DP.Address changed", zap.String("DP.Address", newCfg.DP.Address))
		cfg.DP.Address = newCfg.DP.Address
	}

	if newCfg.Inspect.Port != cfg.Inspect.Port {
		log.Info("Inspect.Port changed", zap.Int("Inspect.Port", newCfg.Inspect.Port))
		cfg.Inspect.Port = newCfg.Inspect.Port
	}

	if newCfg.Inspect.Address != "" && newCfg.Inspect.Address != cfg.Inspect.Address {
		log.Info("Inspect.Address changed", zap.String("newCfg.Inspect.Address", newCfg.Inspect.Address),
			zap.String("newCfg.Inspect.Address", newCfg.Inspect.Address))
		cfg.Inspect.Address = newCfg.Inspect.Address
	} else if newCfg.Inspect.Address == "" {
		// 只有地址和端口指向是空的时候才会使用dpde http配置进行数据获取
		cfg.Inspect.Address = "dp-inspect"
	}

	return nil
}
