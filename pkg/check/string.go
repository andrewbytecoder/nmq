package check

import (
	"fmt"
	"regexp"
)

// IsNumeric 检查字符串是否只包含数字字符
// 参数 s: 待检查的字符串
// 返回值: 如果字符串只包含数字字符则返回 true，否则返回 false
func IsNumeric(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// ValidateAnyEmpty 检查传入的字符串参数中是否有空字符串
// 参数 param: 可变参数，接受多个字符串参数
// 返回值: 如果任意一个字符串参数为空则返回 true，否则返回 false
func ValidateAnyEmpty(param ...string) bool {
	for _, v := range param {
		if v == "" {
			return true
		}
	}
	return false
}

func ValidateAnyNotEmpty(param ...string) bool {
	for _, v := range param {
		if v != "" {
			return true
		}
	}
	return false
}

func ValidateAllEmpty(param ...string) bool {
	for _, v := range param {
		if v != "" {
			return false
		}
	}
	return true
}

// ValidateProductName 验证 productName 是否合法。
// 规则：以小写字母开头，后续可包含小写字母、数字或连字符（-），
// 但不能以连字符结尾，且不能有两个连续的连字符。
// 正则与 hostname 验证相同：^[a-z](-[a-z0-9]+|[a-z0-9]*)* $
func ValidateProductName(productName string) error {
	// 使用 MustCompile 在程序启动时 panic（如果正则错误），适合常量正则
	re := regexp.MustCompile(`^[a-z](-[a-z0-9]+|[a-z0-9]*)*$`)
	valid := re.MatchString(productName)
	if !valid {
		return fmt.Errorf("product name %s is invalid", productName)
	}
	return nil
}
