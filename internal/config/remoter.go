package config

type RemoterConfig struct {
	EnableSSH *bool `mapstructure:"enable_ssh" json:"enable_ssh" yaml:"enable_ssh"`
}

func (c RemoterConfig) SSHEnabled() bool {
	return c.EnableSSH == nil || *c.EnableSSH
}

func GetRemoterConfig() *RemoterConfig {
	return &globalConfig.Remoter
}
