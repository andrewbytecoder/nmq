package files

import (
	"os"
	"path/filepath"
)

// SaveFileTo 保存文件到指定路径，如果指定的文件名存在则覆盖原文件
func SaveFileTo(fileName string, data []byte) error {
	// 确保对应的文件路径存在，目录需要执行位(0755)，否则新建出来的目录无法写入
	dir := filepath.Dir(fileName)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	return os.WriteFile(fileName, data, 0644) // 将 YAML 数据写入文件，权限设置为 0644
}
