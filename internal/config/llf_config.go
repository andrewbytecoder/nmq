package config

type LLFConfig struct {
	Configs      ConfigsMap             `mapstructure:"configs" yaml:"configs"`
	CmdTemplates map[string]CmdTemplate `mapstructure:"cmd_templates" yaml:"cmd_templates"`
}

type ConfigsMap struct {
	LLFCurrent LogModuleMap `mapstructure:"llf_current" yaml:"llf_current"`
	LLFHistory LogModuleMap `mapstructure:"llf_history" yaml:"llf_history"`
	LLFFtp     LogModuleMap `mapstructure:"llf_ftp" yaml:"llf_ftp"`
	HBP        LogModuleMap `mapstructure:"hbp" yaml:"hbp"`
	Others     LogModuleMap `mapstructure:"others" yaml:"others"`
}

type LogModuleMap map[string]LogPathConfig

type LogPathConfig struct {
	BaseDir string `mapstructure:"base_dir" yaml:"base_dir"`
	Regex   string `mapstructure:"regex" yaml:"regex"`
}

type CmdTemplate struct {
	Value     string   `mapstructure:"value" yaml:"value"`
	Variables []string `mapstructure:"variables" yaml:"variables"`
}

func GetLLFConfig() *LLFConfig {
	return &globalConfig.LLF
}

func GetLLFCurrentConfig() LogModuleMap {
	return GetLLFConfig().Configs.LLFCurrent
}
