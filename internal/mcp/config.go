package mcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/wecom/cli/internal/auth"
	"github.com/wecom/cli/internal/constants"
	"github.com/wecom/cli/internal/crypto"
	"github.com/wecom/cli/internal/fsutil"
)

// McpConfigItem MCP 配置项
type McpConfigItem struct {
	URL           string `json:"url"`            // MCP 服务 URL
	TransportType string `json:"type"`           // 传输类型
	IsAuthed      bool   `json:"is_authed"`      // 是否已授权
	BizType       string `json:"biz_type"`       // 业务类型
}

// GetMcpConfigRequest 获取 MCP 配置请求
type GetMcpConfigRequest struct {
	BotID     string `json:"bot_id"`
	Time      uint64 `json:"time"`
	Nonce     string `json:"nonce"`
	Signature string `json:"signature"`
}

// GetMcpConfigResponse 获取 MCP 配置响应
type GetMcpConfigResponse struct {
	ErrCode int             `json:"errcode"`
	ErrMsg  string          `json:"errmsg"`
	List    []McpConfigItem `json:"list"`
}

// Build 构建请求并生成签名
func (r *GetMcpConfigRequest) Build() error {
	bot, err := auth.GetBotInfo()
	if err != nil {
		return errors.New("未找到企业微信机器人信息，请先运行 wecom-cli init")
	}

	r.BotID = bot.ID
	r.Time = uint64(time.Now().Unix())
	r.Nonce = GenReqID("mcp")
	r.Signature = Sign(bot.Secret, bot.ID, r.Time, r.Nonce)
	return nil
}

const mcpConfigFile = "mcp_config.enc"

// getMcpConfigPath 返回 MCP 配置文件路径
func getMcpConfigPath() string {
	return filepath.Join(constants.ConfigDir(), mcpConfigFile)
}

// LoadMcpConfig 从本地缓存加载 MCP 配置
func LoadMcpConfig() ([]McpConfigItem, error) {
	path := getMcpConfigPath()
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var items []McpConfigItem
	if err := crypto.TryDecryptData(data, &items); err != nil {
		return nil, err
	}
	return items, nil
}

// SaveMcpConfig 保存 MCP 配置到本地缓存
func SaveMcpConfig(items []McpConfigItem) error {
	key, err := crypto.LoadExistingKey()
	if err != nil {
		key = crypto.GenerateRandomKey()
		if err := crypto.SaveKey(key); err != nil {
			return err
		}
	}

	encrypted, err := crypto.EncryptData(items, key)
	if err != nil {
		return err
	}

	path := getMcpConfigPath()
	return fsutil.AtomicWrite(path, encrypted, 0600)
}

// ClearMcpConfig 清除 MCP 配置缓存
func ClearMcpConfig() {
	os.Remove(getMcpConfigPath())
}

// GetMcpConfig 获取 MCP 配置（优先从缓存）
func GetMcpConfig() (*GetMcpConfigResponse, error) {
	if items, err := LoadMcpConfig(); err == nil {
		return &GetMcpConfigResponse{
			ErrCode: 0,
			ErrMsg:  "ok (cached)",
			List:    items,
		}, nil
	}
	return FetchMcpConfig()
}

// FetchMcpConfig 从服务器获取 MCP 配置
func FetchMcpConfig() (*GetMcpConfigResponse, error) {
	req := &GetMcpConfigRequest{}
	if err := req.Build(); err != nil {
		return nil, err
	}

	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequest("POST", constants.McpConfigEndpoint(), bytes.NewReader(jsonData))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("MCP 网络请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get_mcp_config failed with status %d", resp.StatusCode)
	}

	var result GetMcpConfigResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if result.ErrCode != 0 {
		return nil, fmt.Errorf("获取 MCP 配置失败: [%d] %s", result.ErrCode, result.ErrMsg)
	}

	// 保存到缓存
	if err := SaveMcpConfig(result.List); err != nil {
		// 缓存失败不返回错误，继续
		_ = err
	}

	return &result, nil
}

// GetMcpURL 获取指定品类的 MCP URL
func GetMcpURL(category string) (string, error) {
	resp, err := GetMcpConfig()
	if err != nil {
		return "", err
	}

	for _, item := range resp.List {
		if item.BizType == category {
			return item.URL, nil
		}
	}

	return "", fmt.Errorf("当前企业暂不支持 %s 命令", category)
}
