package config

type PkgConfig struct {
	TmpDir               string `mapstructure:"tmp_dir" json:"tmp_dir" yaml:"tmp_dir"`
	TarTemp              string `mapstructure:"tar_temp" json:"tar_temp" yaml:"tar_temp"`
	PkgDir               string `mapstructure:"pkg_dir" json:"pkg_dir" yaml:"pkg_dir"`
	DPConfigDir          string `mapstructure:"dp_config_dir" json:"dp_config_dir" yaml:"dp_config_dir"`
	BusinessDir          string `mapstructure:"business_dir" json:"business_dir" yaml:"business_dir"` // BusinessConfig
	DeployDetailFileName string `mapstructure:"deploy_detail_file_name" json:"deploy_detail_file_name" yaml:"deploy_detail_file_name"`
	ManifestDir          string `mapstructure:"manifest_dir" json:"manifest_dir" yaml:"manifest_dir"`
	HelmCharDir          string `mapstructure:"helm_char_dir" json:"helm_char_dir" yaml:"helm_char_dir"`
	ValuesDir            string `mapstructure:"values_dir" json:"values_dir" yaml:"values_dir"`
}

func GetPkgConfig() *PkgConfig {
	return &globalConfig.Pkg
}

// GetTarTempDir 获取 tar_temp 目录
// @description: /home/dp/packages/tarTemp
// 返回值: tar_temp 目录
func GetTarTempDir() string {
	return GetPkgConfig().TarTemp
}

// GetPkgDir 获取 pkg_dir 目录
// @description: /home/dp/packages
// 返回值: pkg_dir 目录
func GetPkgDir() string {
	return GetPkgConfig().PkgDir
}

// GetDPConfigDir 获取 dp_config_dir 目录
// @description: /home/dp/packages/DPConfig
// 返回值: dp_config_dir 目录
func GetDPConfigDir() string {
	return GetPkgConfig().DPConfigDir
}

// GetBusinessDir 获取 business_dir 目录
// @description: /home/dp/packages/BusinessConfig
// 返回值: business_dir 目录
func GetBusinessDir() string {
	return GetPkgConfig().BusinessDir
}

// GetTmpDir 获取 tmp_dir 目录
// @description: /home/dp/packages/temp_dir
// 返回值: tmp_dir 目录
func GetTmpDir() string {
	return GetPkgConfig().TmpDir
}

// GetDeployDetailFileName 获取 deploy_detail_file_name 文件名
func GetDeployDetailFileName() string {
	return GetPkgConfig().DeployDetailFileName
}

func GetManifestDir() string {
	return GetPkgConfig().ManifestDir
}

func GetHelmCharDir() string {
	return GetPkgConfig().HelmCharDir
}

func GetValuesDir() string {
	return GetPkgConfig().ValuesDir
}
