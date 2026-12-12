package config

import (
	"time"

	"github.com/andrewbytecoder/nmq/pkg/convert"
)

type JWT struct {
	SigningKey  string `mapstructure:"signing_key" json:"signing_key" yaml:"signing_key"`    // jwt签名
	ExpiresTime string `mapstructure:"expires_time" json:"expires_time" yaml:"expires_time"` // 过期时间
	BufferTime  string `mapstructure:"buffer_time" json:"buffer_time" yaml:"buffer_time"`    // 缓冲时间
	Issuer      string `mapstructure:"issuer" json:"issuer" yaml:"issuer"`                   // 签发者
}

func GetJWT() *JWT {
	return &globalConfig.JWT
}

// GetSignKey 获取JWT签名密钥
func (j *JWT) GetSignKey() string {
	return j.SigningKey
}

// GetExpiresTime 获取JWT过期时间配置 单位 seconds
func (j *JWT) GetExpiresTime() int64 {
	dr, _ := convert.HumanDuration(j.ExpiresTime)
	return time.Now().Add(dr).Unix()
}

// GetBufferTime 获取JWT缓冲时间配置
func (j *JWT) GetBufferTime() string {
	return j.BufferTime
}

// GetIssuer 获取JWT签发者信息
func (j *JWT) GetIssuer() string {
	return j.Issuer
}
