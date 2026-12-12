package config

import (
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestCaptchaTypeDefaultsAndNormalizes(t *testing.T) {
	for name, captchaType := range map[string]struct {
		value string
		want  string
	}{
		"default": {},
		"digit":   {value: " DIGIT ", want: CaptchaTypeDigit},
		"math":    {value: "Math", want: CaptchaTypeMath},
		"string":  {value: "string", want: CaptchaTypeString},
	} {
		t.Run(name, func(t *testing.T) {
			captcha := Captcha{Type: captchaType.value}
			want := captchaType.want
			if want == "" {
				want = CaptchaTypeDigit
			}
			if got := captcha.GetType(); got != want {
				t.Fatalf("GetType()=%q want=%q", got, want)
			}
		})
	}
}

func TestViperParsesCaptchaType(t *testing.T) {
	v := viper.New()
	v.SetConfigType("yaml")
	if err := v.ReadConfig(strings.NewReader("captcha:\n  type: math\n  key_long: 6\n")); err != nil {
		t.Fatal(err)
	}
	var parsed Config
	if err := v.Unmarshal(&parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.Captcha.GetType() != CaptchaTypeMath || parsed.Captcha.KeyLong != 6 {
		t.Fatalf("parsed captcha=%#v", parsed.Captcha)
	}
}
