package config

type MicroPlatConfig struct {
	ServiceManagerHTTPSPort uint `mapstructure:"service_manager_https_port"`
	ServiceManagerHTTPPort  uint `mapstructure:"service_manager_http_port"`
}

func GetMicroPlatConfig() *MicroPlatConfig {
	return &globalConfig.MicroPlat
}

func GetMicroPlatServiceManagerHTTPSPort() uint {
	return globalConfig.MicroPlat.ServiceManagerHTTPSPort
}

func GetMicroPlatServiceManagerHTTPPort() uint {
	return globalConfig.MicroPlat.ServiceManagerHTTPPort
}
