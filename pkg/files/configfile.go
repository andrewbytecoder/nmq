package files

import (
	"bytes"
	"encoding/json"
	"os"

	"gopkg.in/yaml.v3"
)

// MarshalYAML serializes YAML using the conventional two-space indentation
// used by Kubernetes configuration and manifests.
func MarshalYAML(data any) ([]byte, error) {
	var output bytes.Buffer
	encoder := yaml.NewEncoder(&output)
	encoder.SetIndent(2)
	if err := encoder.Encode(data); err != nil {
		return nil, err
	}
	if err := encoder.Close(); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

// GetConfigByYamlFile 从指定的 YAML 文件路径读取配置数据，并将其解析为指定类型的结构体
// 泛型参数 T 表示目标配置结构体的类型
// 参数 filePath 表示 YAML 配置文件的路径
// 返回值包括解析后的配置数据和可能发生的错误
func GetConfigByYamlFile[T any](filePath string) (T, error) {
	var result T                       // 声明结果变量，用于存储解析后的数据
	data, err := os.ReadFile(filePath) // 读取指定路径的文件内容
	if err != nil {                    // 如果文件读取失败
		return result, err // 返回零值和错误信息
	}
	err = yaml.Unmarshal(data, &result) // 将 YAML 数据解析到 result 变量中
	return result, err                  // 返回解析结果和可能的错误
}

// WriteConfigByYamlFile 将指定数据序列化为 YAML 格式并写入到指定文件路径
// 泛型参数 T 表示要写入的数据结构体类型
// 参数 filePath 表示要写入的文件路径
// 参数 data 表示要写入的数据
// 返回值为写入过程中可能发生的错误
func WriteConfigByYamlFile[T any](filePath string, data T) error {
	yamlData, err := MarshalYAML(data) // 将数据序列化为 YAML 格式
	if err != nil {                    // 如果序列化失败
		return err // 返回序列化错误
	}
	return os.WriteFile(filePath, yamlData, 0644) // 将 YAML 数据写入文件，权限设置为 0644
}

// GetConfigByJsonFile 从指定的 JSON 文件路径读取配置数据，并将其解析为指定类型的结构体
// 泛型参数 T 表示目标配置结构体的类型
// 参数 filePath 表示 JSON 配置文件的路径
// 返回值包括解析后的配置数据和可能发生的错误
func GetConfigByJsonFile[T any](filePath string) (T, error) {
	var result T                       // 声明结果变量，用于存储解析后的数据
	data, err := os.ReadFile(filePath) // 读取指定路径的文件内容
	if err != nil {                    // 如果文件读取失败
		return result, err // 返回零值和错误信息
	}
	err = json.Unmarshal(data, &result) // 将 JSON 数据解析到 result 变量中
	return result, err                  // 返回解析结果和可能的错误
}

// WriteConfigByJsonFile 将指定数据序列化为 JSON 格式并写入到指定文件路径
// 泛型参数 T 表示要写入的数据结构体类型
// 参数 filePath 表示要写入的文件路径
// 参数 data 表示要写入的数据
// 返回值为写入过程中可能发生的错误
func WriteConfigByJsonFile[T any](filePath string, data T) error {
	jsonData, err := json.Marshal(data) // 将数据序列化为 JSON 格式
	if err != nil {                     // 如果序列化失败
		return err // 返回序列化错误
	}
	return os.WriteFile(filePath, jsonData, 0644) // 将 JSON 数据写入文件，权限设置为 0644
}
