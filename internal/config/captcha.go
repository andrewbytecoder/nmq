package config

import "strings"

const (
	CaptchaTypeDigit  = "digit"
	CaptchaTypeMath   = "math"
	CaptchaTypeString = "string"
)

type Captcha struct {
	Type               string `mapstructure:"type" json:"type" yaml:"type"`                                                 // 验证码类型：digit、math、string
	KeyLong            int    `mapstructure:"key_long" json:"key_long" yaml:"key_long"`                                     // 验证码长度
	ImgWidth           int    `mapstructure:"img_width" json:"img_width" yaml:"img_width"`                                  // 验证码宽度
	ImgHeight          int    `mapstructure:"img_height" json:"img_height" yaml:"img_height"`                               // 验证码高度
	OpenCaptcha        int    `mapstructure:"open_captcha" json:"open_captcha" yaml:"open_captcha"`                         // 防爆破验证码开启此数，0代表每次登录都需要验证码，其他数字代表错误密码次数，如3代表错误三次后出现验证码
	OpenCaptchaTimeOut int    `mapstructure:"open_captcha_timeout" json:"open_captcha_timeout" yaml:"open_captcha_timeout"` // 防爆破验证码超时时间，单位：s(秒)
}

// GetType 获取验证码类型，未配置时兼容原有数字验证码。
func (c *Captcha) GetType() string {
	captchaType := strings.ToLower(strings.TrimSpace(c.Type))
	if captchaType == "" {
		return CaptchaTypeDigit
	}
	return captchaType
}

// GetKeyLong 获取验证码长度
func (c *Captcha) GetKeyLong() int {
	return c.KeyLong
}

// GetImgWidth 获取验证码图片宽度
func (c *Captcha) GetImgWidth() int {
	return c.ImgWidth
}

// GetImgHeight 获取验证码图片高度
func (c *Captcha) GetImgHeight() int {
	return c.ImgHeight
}

// GetOpenCaptcha 获取防爆破验证码开启条件
// 返回值：0代表每次登录都需要验证码，其他数字代表错误密码次数后出现验证码
func (c *Captcha) GetOpenCaptcha() int {
	return c.OpenCaptcha
}

// GetOpenCaptchaTimeOut 获取防爆破验证码超时时间
// 返回值：超时时间，单位为秒
func (c *Captcha) GetOpenCaptchaTimeOut() int {
	return c.OpenCaptchaTimeOut
}
