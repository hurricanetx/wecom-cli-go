package constants

import (
	"os"
	"path/filepath"
)

const (
	// DefaultMcpConfigEndpoint 默认 MCP 配置端点
	DefaultMcpConfigEndpoint = "https://qyapi.weixin.qq.com/cgi-bin/aibot/cli/get_mcp_config"
)

// 环境变量名
const (
	// EnvConfigDir 配置目录环境变量
	EnvConfigDir = "WECOM_CLI_CONFIG_DIR"
	// EnvTmpDir 临时目录环境变量
	EnvTmpDir = "WECOM_CLI_TMP_DIR"
	// EnvLogLevel 日志级别环境变量
	EnvLogLevel = "WECOM_CLI_LOG_LEVEL"
	// EnvLogFile 日志文件目录环境变量
	EnvLogFile = "WECOM_CLI_LOG_FILE"
	// EnvMcpConfigEndpoint MCP 配置端点环境变量
	EnvMcpConfigEndpoint = "WECOM_CLI_MCP_CONFIG_ENDPOINT"
)

// ConfigDir 返回配置目录路径
func ConfigDir() string {
	if dir := os.Getenv(EnvConfigDir); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", ".config", "wecom")
	}
	return filepath.Join(home, ".config", "wecom")
}

// MediaDir 返回媒体临时目录路径
func MediaDir() string {
	if dir := os.Getenv(EnvTmpDir); dir != "" {
		return filepath.Join(dir, "media")
	}
	return filepath.Join(os.TempDir(), "wecom", "media")
}

// McpConfigEndpoint 返回 MCP 配置端点 URL
func McpConfigEndpoint() string {
	if endpoint := os.Getenv(EnvMcpConfigEndpoint); endpoint != "" {
		return endpoint
	}
	return DefaultMcpConfigEndpoint
}
