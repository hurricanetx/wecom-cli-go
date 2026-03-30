package media

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/wecom/cli/internal/fsutil"
)

const (
	// InboundMaxBytes 最大允许的文件大小 (20MB)
	InboundMaxBytes = 20 * 1024 * 1024
)

// InterceptMediaResponse 拦截 get_msg_media 响应
// 解码 base64，保存到本地，替换响应
func InterceptMediaResponse(res json.RawMessage) (json.RawMessage, error) {
	var response map[string]interface{}
	if err := json.Unmarshal(res, &response); err != nil {
		return res, nil // 解析失败，返回原样
	}

	result, ok := response["result"].(map[string]interface{})
	if !ok {
		return res, nil
	}

	content, ok := result["content"].([]interface{})
	if !ok {
		return res, nil
	}

	// 查找 text 类型的内容
	var textItem map[string]interface{}
	for _, item := range content {
		if itemMap, ok := item.(map[string]interface{}); ok {
			if itemType, ok := itemMap["type"].(string); ok && itemType == "text" {
				if text, ok := itemMap["text"].(string); ok && text != "" {
					textItem = itemMap
					break
				}
			}
		}
	}

	if textItem == nil {
		return res, nil
	}

	text := textItem["text"].(string)

	// 解析业务 JSON
	var bizData map[string]interface{}
	if err := json.Unmarshal([]byte(text), &bizData); err != nil {
		return res, nil // 不是 JSON 格式，返回原样
	}

	// 检查错误码
	errCode, _ := bizData["errcode"].(float64)
	if errCode != 0 {
		return res, nil
	}

	mediaItem, ok := bizData["media_item"].(map[string]interface{})
	if !ok {
		return res, nil
	}

	base64Data, ok := mediaItem["base64_data"].(string)
	if !ok || base64Data == "" {
		return res, nil
	}

	mediaName, _ := mediaItem["name"].(string)
	mediaType, _ := mediaItem["type"].(string)
	mediaID, _ := mediaItem["media_id"].(string)

	// 解码 base64
	buffer, err := base64.StdEncoding.DecodeString(base64Data)
	if err != nil {
		return nil, fmt.Errorf("base64 解码失败: %w", err)
	}

	// 检查大小
	if len(buffer) > InboundMaxBytes {
		return nil, fmt.Errorf("媒体文件过大: %d 字节 (最大 %d 字节)", len(buffer), InboundMaxBytes)
	}

	// 检测 MIME 类型
	contentType := DetectMime(mediaName, buffer)

	// 保存文件
	filePath, err := SaveMedia(mediaName, mediaID, contentType, buffer)
	if err != nil {
		return nil, err
	}

	// 构建新响应
	newBizData := map[string]interface{}{
		"errcode": 0,
		"errmsg":  "ok",
		"media_item": map[string]interface{}{
			"media_id":     mediaID,
			"name":         mediaName,
			"type":         mediaType,
			"local_path":   filePath,
			"size":         len(buffer),
			"content_type": contentType,
		},
	}

	newText, _ := json.Marshal(newBizData)
	newResponse := map[string]interface{}{
		"result": map[string]interface{}{
			"content": []map[string]interface{}{
				{
					"type": "text",
					"text": string(newText),
				},
			},
		},
	}

	return json.Marshal(newResponse)
}

// SaveMedia 保存媒体文件到临时目录
func SaveMedia(name, mediaID, contentType string, data []byte) (string, error) {
	// 确定文件名
	filename := name
	if filename == "" {
		// 从 mediaID 生成文件名
		filename = mediaID
		// 添加扩展名
		if ext := GetExtFromMime(contentType); ext != "" {
			filename += ext
		}
	}

	// 清理文件名
	filename = sanitizeFilename(filename)

	// 确保目录存在
	mediaDir := GetMediaDir()
	if err := os.MkdirAll(mediaDir, 0755); err != nil {
		return "", err
	}

	// 处理文件名冲突
	filePath := filepath.Join(mediaDir, filename)
	base := filepath.Base(filename)
	ext := filepath.Ext(base)
	nameOnly := strings.TrimSuffix(base, ext)

	for i := 1; i <= 100; i++ {
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			// 文件不存在，可以写入
			if err := fsutil.AtomicWrite(filePath, data, 0644); err != nil {
				return "", err
			}
			return filePath, nil
		}
		// 文件名冲突，添加序号
		newName := nameOnly + "." + strconv.Itoa(i) + ext
		filePath = filepath.Join(mediaDir, newName)
	}

	return "", errors.New("无法找到可用的文件名")
}

// sanitizeFilename 清理文件名，移除非法字符
func sanitizeFilename(name string) string {
	// 移除路径分隔符和非法字符
	replacer := strings.NewReplacer(
		"/", "_",
		"\\", "_",
		":", "_",
		"*", "_",
		"?", "_",
		"\"", "_",
		"<", "_",
		">", "_",
		"|", "_",
	)
	return replacer.Replace(name)
}
