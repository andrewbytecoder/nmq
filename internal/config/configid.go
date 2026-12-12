package config

import "fmt"

type ConfigIdGenStrategy int

//go:generate stringer -type=ConfigIdGenStrategy -linecomment -output=configidgenstrategy_string.go
const (
	ConfigIdAutoIncrement ConfigIdGenStrategy = iota // auto_increment
	ConfigIdHash                                     // hash
)

type ConfigIdLayout struct {
	MaxIDCs            uint32 `mapstructure:"max_idcs" json:"max_idcs" yaml:"max_idcs"`
	MaxProductsPerIDC  uint32 `mapstructure:"max_products_per_idc" json:"max_products_per_idc" yaml:"max_products_per_idc"`
	MaxNodesPerProduct uint32 `mapstructure:"max_nodes_per_product" json:"max_nodes_per_product" yaml:"max_nodes_per_product"`
	MaxServicesPerNode uint32 `mapstructure:"max_service_per_node" json:"max_service_per_node" yaml:"max_service_per_node"`
	MaxInstancesPerSvc uint32 `mapstructure:"max_instances_per_svc" json:"max_instances_per_svc" yaml:"max_instances_per_svc"`
}

func DefaultConfigIdLayout() ConfigIdLayout {
	return ConfigIdLayout{
		MaxIDCs:            8,
		MaxProductsPerIDC:  8,
		MaxNodesPerProduct: 8,
		MaxServicesPerNode: 256,
		MaxInstancesPerSvc: 32,
	}
}

func GetConfigIdGenStrategy() string {
	if !IsPlatConfigEnabled() {
		return ConfigIdAutoIncrement.String()
	}
	return globalConfig.ConfigIdGenStrategy
}

func normalizeConfigIdSettings(config *Config) error {
	if config.PlatConfig.EnablePlatConfig != nil && !*config.PlatConfig.EnablePlatConfig {
		config.ConfigIdGenStrategy = ConfigIdAutoIncrement.String()
	}
	if config.ConfigIdGenStrategy == "" {
		config.ConfigIdGenStrategy = ConfigIdAutoIncrement.String()
	}
	if config.ConfigIdLayout == (ConfigIdLayout{}) {
		config.ConfigIdLayout = DefaultConfigIdLayout()
	}
	if config.ConfigIdGenStrategy != ConfigIdAutoIncrement.String() &&
		config.ConfigIdGenStrategy != ConfigIdHash.String() {
		return fmt.Errorf("invalid config_id_strategy: %s", config.ConfigIdGenStrategy)
	}
	if config.ConfigIdGenStrategy == ConfigIdHash.String() {
		layout := config.ConfigIdLayout
		if layout.MaxIDCs == 0 || layout.MaxProductsPerIDC == 0 || layout.MaxNodesPerProduct == 0 ||
			layout.MaxServicesPerNode == 0 || layout.MaxInstancesPerSvc == 0 {
			return fmt.Errorf("invalid config_id_layout: %+v", layout)
		}
	}
	return nil
}
