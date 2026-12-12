package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/andrewbytecoder/nmq/pkg/files"
	"github.com/andrewbytecoder/nmq/pkg/network"
	"gopkg.in/yaml.v3"
)

// UpdateRuntimeAddress 首次启动ncp是以127.0.0.1的形式向外提供服务的
// 只有界面下发ConfigEnv之后，才能获取整个集群的IP, HostName等相关配置
// 配置下发的时候，计算出本机的IP是什么，然后将配置中对应Address修改为本机IP地址
// 默认使用InternalIP
func UpdateRuntimeAddress(configPath, workDir, addr string) error {
	address := network.NormalizeIP(addr)
	if address == "" {
		return fmt.Errorf("local NCP address is not a valid IP")
	}
	resolved, err := resolveRuntimeConfigPath(configPath, workDir)
	if err != nil {
		return err
	}
	content, err := os.ReadFile(resolved)
	if err != nil {
		return fmt.Errorf("read NCP config: %w", err)
	}
	updated, err := renderRuntimeAddressConfig(content, address)
	if err != nil {
		return err
	}
	mode := os.FileMode(0o600)
	if info, statErr := os.Stat(resolved); statErr == nil {
		mode = info.Mode().Perm()
	}
	temporary := resolved + ".address.tmp"
	if err := os.WriteFile(temporary, updated, mode); err != nil {
		return fmt.Errorf("write temporary NCP config: %w", err)
	}
	if err := os.WriteFile(resolved+".address.bak", content, mode); err != nil {
		_ = os.Remove(temporary)
		return fmt.Errorf("backup NCP config: %w", err)
	}
	if err := os.Rename(temporary, resolved); err != nil {
		_ = os.Remove(temporary)
		return fmt.Errorf("replace NCP config: %w", err)
	}
	globalConfig.Address = address
	globalConfig.DP.Address = address
	return nil
}

// WriteRuntimeAddressConfig writes a peer-specific config copy without
// changing the source file or this process's in-memory configuration.
func WriteRuntimeAddressConfig(sourcePath, targetPath, addr string) error {
	address := network.NormalizeIP(addr)
	if address == "" {
		return fmt.Errorf("NCP address is not a valid IP")
	}
	content, err := os.ReadFile(sourcePath)
	if err != nil {
		return fmt.Errorf("read source NCP config: %w", err)
	}
	updated, err := renderRuntimeAddressConfig(content, address)
	if err != nil {
		return err
	}
	return os.WriteFile(targetPath, updated, 0o600)
}

func renderRuntimeAddressConfig(content []byte, address string) ([]byte, error) {
	var root map[string]any
	if err := yaml.Unmarshal(content, &root); err != nil {
		return nil, fmt.Errorf("parse NCP config: %w", err)
	}
	root["address"] = address
	dp, _ := root["dp"].(map[string]any)
	if dp == nil {
		dp = make(map[string]any)
	}
	dp["address"] = address
	root["dp"] = dp
	updated, err := files.MarshalYAML(root)
	if err != nil {
		return nil, fmt.Errorf("encode NCP config: %w", err)
	}
	return updated, nil
}

func resolveRuntimeConfigPath(configPath, workDir string) (string, error) {
	configPath = strings.TrimSpace(configPath)
	if configPath != "" {
		if filepath.IsAbs(configPath) {
			return configPath, nil
		}
		candidate := filepath.Join(workDir, configPath)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}
	for _, candidate := range []string{filepath.Join(workDir, "config", "ncp.yaml"), filepath.Join(workDir, "ncp.yaml")} {
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("NCP config file %q was not found under %q", configPath, workDir)
}
