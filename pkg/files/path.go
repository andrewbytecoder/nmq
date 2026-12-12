package files

import (
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func ConstructPath(dir string, fileName string) string {
	if dir == "." || dir == "./" {
		return "./" + path.Join("", fileName)
	}
	return path.Join(dir, fileName)
}

// PathToUniqueID 将路径转换为唯一ID
// 例如: "/home/data/" -> "0-home-data"
//
//	"/" -> "0"
//	"/var/log" -> "0-var-log"
func PathToUniqueID(prefix, p string) string {
	//	 兼容 windows，将路径中的 \ 替换为 /
	// 如果是Linux 就不进行任何处理
	unixStylePath := filepath.ToSlash(p)

	// 1. 清理路径，去除首尾斜杠，处理连续斜杠
	cleanPath := path.Clean(unixStylePath)
	// 2. 如果是根路径，直接返回 "0"
	if cleanPath == "/" || len(cleanPath) == 0 {
		return prefix
	}
	// 3. 去除开头的斜杠，然后按斜杠分割
	// path.Clean 保证了路径以 "/" 开头（除了根路径已处理）
	// 所以我们去掉第一个字符（即开头的 "/"）
	var trimmedPath string
	if cleanPath[0] == '/' {
		trimmedPath = cleanPath[1:]
	} else {
		trimmedPath = cleanPath
	}

	// 4. 按 "/" 分割路径部分
	parts := strings.Split(trimmedPath, "/")

	// 5. 过滤掉空的部分（虽然 path.Clean 通常不会产生空部分，但为了健壮性）
	var nonEmptyParts []string
	for _, part := range parts {
		if part != "" {
			nonEmptyParts = append(nonEmptyParts, part)
		}
	}

	// 6. 如果没有有效部分（理论上不会发生，因为根路径已处理），返回 "0"
	if len(nonEmptyParts) == 0 {
		return prefix
	}

	// 7. 用 "-" 连接所有部分，并添加前缀 "0-"
	return prefix + "-" + strings.Join(nonEmptyParts, "-")
}

// CopyPath copies file or directory tree from src to dst.
func CopyPath(src, dst string) error {
	st, err := os.Stat(src)
	if err != nil {
		return err
	}
	if st.IsDir() {
		return CopyDirTree(src, dst)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

// CopyDirTree copies directory tree from src to dst.
func CopyDirTree(src, dst string) error {
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		_ = os.MkdirAll(filepath.Dir(target), 0o755)
		return CopyPath(path, target)
	})
}
