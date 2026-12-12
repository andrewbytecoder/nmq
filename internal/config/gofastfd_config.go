package config

type GoFdClientConfig struct {
	MaxUploadAttempts   int `mapstructure:"max_upload_attempts"`
	MaxDownloadAttempts int `mapstructure:"max_download_attempts"`
	UploadTimeout       int `mapstructure:"upload_timeout"`
	DownloadTimeout     int `mapstructure:"download_timeout"`
	UploadChunkSizeMB   int `mapstructure:"upload_chunk_size_mb"`
}

func GetGoFdClientConfig() *GoFdClientConfig {
	return &globalConfig.GoFdClient
}

func GetMaxUploadAttempts() int {
	return GetGoFdClientConfig().MaxUploadAttempts
}

func GetMaxDownloadAttempts() int {
	return GetGoFdClientConfig().MaxDownloadAttempts
}

func GetUploadTimeout() int {
	return GetGoFdClientConfig().UploadTimeout
}

func GetDownloadTimeout() int {
	return GetGoFdClientConfig().DownloadTimeout
}

func GetUploadChunkSizeMB() int {
	return GetGoFdClientConfig().UploadChunkSizeMB
}
