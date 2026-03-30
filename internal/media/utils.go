package media

import (
	"bytes"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/wecom/cli/internal/constants"
	"mime"
)

// DetectMime 根据文件名和 magic bytes 检测 MIME 类型
func DetectMime(filename string, data []byte) string {
	// 1. 优先从文件名扩展名检测
	if filename != "" {
		ext := filepath.Ext(filename)
		if ext != "" {
			if m := mime.TypeByExtension(ext); m != "" {
				return m
			}
		}
	}

	// 2. 从 magic bytes 检测
	if len(data) >= 4 {
		// PNG
		if bytes.HasPrefix(data, []byte{0x89, 0x50, 0x4E, 0x47}) {
			return "image/png"
		}
		// JPEG
		if bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}) {
			return "image/jpeg"
		}
		// GIF
		if bytes.HasPrefix(data, []byte{0x47, 0x49, 0x46}) {
			return "image/gif"
		}
		// WEBP
		if len(data) >= 12 && string(data[8:12]) == "WEBP" {
			return "image/webp"
		}
		// PDF
		if bytes.HasPrefix(data, []byte{0x25, 0x50, 0x44, 0x46}) {
			return "application/pdf"
		}
		// MP4
		if len(data) >= 12 && (string(data[4:8]) == "ftyp" || string(data[4:8]) == "moov") {
			return "video/mp4"
		}
	}

	// 3. 使用 http.DetectContentType
	return http.DetectContentType(data)
}

// GetExtFromMime 从 MIME 类型获取文件扩展名
func GetExtFromMime(mimeType string) string {
	// 处理带参数的 MIME 类型
	mimeType = strings.Split(mimeType, ";")[0]

	exts, err := mime.ExtensionsByType(mimeType)
	if err != nil || len(exts) == 0 {
		return ""
	}
	return exts[0]
}

// GetMediaDir 获取媒体文件保存目录
func GetMediaDir() string {
	return constants.MediaDir()
}
