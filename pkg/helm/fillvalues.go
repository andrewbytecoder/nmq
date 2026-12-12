// Package helm 提供了 Helm 相关的功能，主要用于处理模板渲染
package helm

import (
	"bytes"         // 用于创建缓冲区，存储模板渲染结果
	"fmt"           // 用于格式化字符串和错误信息
	"os"            // 用于文件操作，如读取文件内容
	"path/filepath" // 用于处理文件路径，如遍历目录
	"text/template" // 用于处理 Go 模板引擎功能
)

// 定义默认的命名空间常量
const (
	defaultNamespace       = "default"     // Kubernetes 默认命名空间
	defaultTillerNamespace = "kube-system" // Tiller（Helm v2 服务端组件）默认命名空间
)

// TemplateParameters 定义模板参数类型，是一个字符串键值对映射
// 用于向模板传递渲染所需的参数
type TemplateParameters map[string]string

// FillInTemplates 根据提供的参数渲染指定路径下的所有模板文件
// dir 参数未被实际使用，函数会固定遍历 "dir/" 目录
// params 是传递给模板的参数映射
// 返回渲染后的文件内容映射和可能发生的错误
func FillInTemplates(dir string, params TemplateParameters) (map[string][]byte, error) {
	// 创建存储渲染结果的映射，key为文件名，value为渲染后的内容
	result := make(map[string][]byte)

	// 遍历 templates/ 目录下的所有文件和子目录
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		// 如果遍历过程中发生错误，则返回包装后的错误信息
		if err != nil {
			return fmt.Errorf("error walking templates directory: %v", err)
		}

		// 如果当前项是目录，则跳过处理
		if info.IsDir() {
			return nil
		}

		// 读取模板文件内容
		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("error reading template file: %v", err)
		}

		// 使用文件名作为模板名称创建并解析模板
		manifestTemplate, err := template.New(info.Name()).Parse(string(content))
		if err != nil {
			return fmt.Errorf("error parsing template: %v", err)
		}

		// 创建一个空的字节缓冲区用于存储模板执行结果
		out := bytes.NewBuffer(nil)

		// 执行模板渲染，将 params 参数传入模板进行替换
		if err := manifestTemplate.Execute(out, params); err != nil {
			return fmt.Errorf("error executing template: %v, file: %q", err, info.Name())
		}

		// 如果渲染结果为空，则跳过该文件
		if len(out.Bytes()) < 1 {
			return nil
		}

		// 将渲染结果存入结果映射中，以文件名为键
		result[info.Name()] = out.Bytes()
		return nil
	})

	// 返回渲染结果和可能的错误
	return result, err
}
