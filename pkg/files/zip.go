package files

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func Unzip(src, dest string) (string, error) {
	return UnzipWithProgress(src, dest, nil)
}

// UnzipWithProgress extracts src and reports uncompressed bytes written. The
// callback is invoked while bytes are copied and once more on completion.
func UnzipWithProgress(src, dest string, progress func(completed, total uint64)) (string, error) {
	// 打开ZIP文件
	r, err := zip.OpenReader(src)
	if err != nil {
		return "", fmt.Errorf("cannot open zip file : %v", err)
	}
	defer r.Close()
	var total uint64
	for _, file := range r.File {
		if !file.FileInfo().IsDir() {
			total += file.UncompressedSize64
		}
	}
	var completed uint64
	if progress != nil {
		progress(0, total)
	}

	// 确保目标目录存在
	if err := os.MkdirAll(dest, 0755); err != nil {
		return "", fmt.Errorf("can not create dest dir: %v", err)
	}

	// 查找压缩文件中的上层目录，后期去除，保证压缩文件压缩方式一致即可
	var topDir string
	bFind := false

	// 遍历ZIP文件中的每个条目
	for _, f := range r.File {
		if !bFind {
			dirSlice := strings.Split(f.Name, "/")
			if len(dirSlice) >= 1 {
				topDir = dirSlice[0]
				bFind = true
			}
		}

		// 构建目标文件路径
		fpath := filepath.Join(dest, f.Name)

		// 安全检查：防止路径遍历攻击
		if !isSafePath(dest, fpath) {
			return "", fmt.Errorf("检测到非法路径: %s", fpath)
		}

		// 如果是目录则创建目录
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(fpath, f.Mode()); err != nil {
				return "", fmt.Errorf("创建目录失败 %s: %v", fpath, err)
			}
			continue
		}

		// 确保父目录存在
		if err := os.MkdirAll(filepath.Dir(fpath), 0755); err != nil {
			return "", fmt.Errorf("创建父目录失败 %s: %v", filepath.Dir(fpath), err)
		}

		// 打开ZIP内的文件
		rc, err := f.Open()
		if err != nil {
			return "", fmt.Errorf("打开压缩文件失败 %s: %v", f.Name, err)
		}

		// 创建目标文件
		outFile, err := os.OpenFile(fpath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			rc.Close()
			return "", fmt.Errorf("创建文件失败 %s: %v", fpath, err)
		}

		// 复制文件内容
		writer := io.Writer(outFile)
		if progress != nil {
			writer = &unzipProgressWriter{
				writer: outFile,
				onWrite: func(written int) {
					completed += uint64(written)
					progress(completed, total)
				},
			}
		}
		_, err = io.Copy(writer, rc)
		outFile.Close()
		rc.Close()

		if err != nil {
			return "", fmt.Errorf("写入文件失败 %s: %v", fpath, err)
		}
	}
	if progress != nil {
		progress(total, total)
	}
	return topDir, nil
}

type unzipProgressWriter struct {
	writer  io.Writer
	onWrite func(int)
}

func (w *unzipProgressWriter) Write(data []byte) (int, error) {
	written, err := w.writer.Write(data)
	if written > 0 {
		w.onWrite(written)
	}
	return written, err
}

// 安全检查函数：确保目标路径在指定的根目录下
func isSafePath(root, target string) bool {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return false
	}

	absTarget, err := filepath.Abs(target)
	if err != nil {
		return false
	}

	rel, err := filepath.Rel(absRoot, absTarget)
	if err != nil {
		return false
	}

	// 检查相对路径是否尝试跳出根目录
	if rel == ".." || filepath.HasPrefix(rel, "../") {
		return false
	}

	return true
}
