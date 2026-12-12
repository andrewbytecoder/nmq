package config

type AppInfo struct {
	AppName    string `mapstructure:"app_name" json:"app_name" yaml:"app_name"`
	AppVersion string `mapstructure:"app_version" json:"app_version" yaml:"app_version"`
}
