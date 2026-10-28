package application

type Config struct {
	enableGoPs      bool
	enablePyroscope bool
	poolSize        int
	configFile      string
	certPath        string
	workDir         string
	remoteWorkDir   string
	metrics         metricsConfig
	components      componentConfig
}

type metricsConfig struct {
	prefix         string
	enabled        bool
	processMetrics bool
	goMetrics      bool
	serverMetrics  bool
}

type componentConfig struct {
	webUIEnabled bool
}

func defaultConfig() Config {
	return Config{
		poolSize:   10,
		configFile: "ncp.yaml",
		metrics: metricsConfig{
			prefix:         "ncp",
			enabled:        true,
			processMetrics: true,
			goMetrics:      true,
			serverMetrics:  true,
		},
		components: componentConfig{webUIEnabled: true},
	}
}
