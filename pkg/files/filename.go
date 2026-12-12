package files

import "strings"

// FileNameStartWith 检查文件名是否以指定前缀开头
// 参数 filename: 待检查的文件名
// 参数 prefix: 前缀字符串
// 返回值: 如果文件名以指定前缀开头则返回 true，否则返回 false
func FileNameStartWith(filename string, prefix string) bool {
	return strings.HasPrefix(filename, prefix)
}

// FileNameEndWith 检查文件名是否以指定后缀结尾
// 参数 filename: 待检查的文件名
// 参数 suffix: 后缀字符串
// 返回值: 如果文件名以指定后缀结尾则返回 true，否则返回 false
func FileNameEndWith(filename string, suffix string) bool {
	return strings.HasSuffix(filename, suffix)
}

// FileNameContains 检查文件名是否包含指定子字符串
// 参数 filename: 待检查的文件名
// 参数 sub: 要查找的子字符串
// 返回值: 如果文件名包含指定子字符串则返回 true，否则返回 false
func FileNameContains(filename string, sub string) bool {
	return strings.Contains(filename, sub)
}

// FileNameEqual 检查文件名是否等于指定名称
// 参数 filename: 待检查的文件名
// 参数 name: 要比较的名称
// 返回值: 如果文件名与指定名称相等则返回 true，否则返回 false
func FileNameEqual(filename string, name string) bool {
	return filename == name
}

// FileNameNotEqual 检查文件名是否不等于指定名称
// 参数 filename: 待检查的文件名
// 参数 name: 要比较的名称
// 返回值: 如果文件名与指定名称不相等则返回 true，否则返回 false
func FileNameNotEqual(filename string, name string) bool {
	return filename != name
}

// FileNameNotStartWith 检查文件名是否不以指定前缀开头
// 参数 filename: 待检查的文件名
// 参数 prefix: 前缀字符串
// 返回值: 如果文件名不以指定前缀开头则返回 true，否则返回 false
func FileNameNotStartWith(filename string, prefix string) bool {
	return !strings.HasPrefix(filename, prefix)
}

// FileNameNotEndWith 检查文件名是否不以指定后缀结尾
// 参数 filename: 待检查的文件名
// 参数 suffix: 后缀字符串
// 返回值: 如果文件名不以指定后缀结尾则返回 true，否则返回 false
func FileNameNotEndWith(filename string, suffix string) bool {
	return !strings.HasSuffix(filename, suffix)
}

// FileNameNotContains 检查文件名是否不包含指定子字符串
// 参数 filename: 待检查的文件名
// 参数 sub: 要查找的子字符串
// 返回值: 如果文件名不包含指定子字符串则返回 true，否则返回 false
func FileNameNotContains(filename string, sub string) bool {
	return !strings.Contains(filename, sub)
}
