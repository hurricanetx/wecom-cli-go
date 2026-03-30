package fsutil

import (
	"os"
	"path/filepath"
)

// AtomicWrite 原子写入文件
// 1. 写入临时文件
// 2. 重命名到目标文件
func AtomicWrite(path string, data []byte, perm os.FileMode) error {
	// 确保目录存在
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	// 创建临时文件
	tmpFile, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()

	// 清理临时文件
	defer os.Remove(tmpPath)

	// 写入数据
	if _, err := tmpFile.Write(data); err != nil {
		tmpFile.Close()
		return err
	}

	// 设置权限
	if perm != 0 {
		if err := tmpFile.Chmod(perm); err != nil {
			tmpFile.Close()
			return err
		}
	}

	// 关闭文件
	if err := tmpFile.Close(); err != nil {
		return err
	}

	// 原子重命名
	return os.Rename(tmpPath, path)
}
