package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/wecom/cli/internal/auth"
	"github.com/wecom/cli/internal/mcp"
)

// InitOptions init 命令选项
type InitOptions struct {
	BotID   string
	Refresh bool
}

// RunInit 运行 init 命令
func RunInit(opts *InitOptions) error {
	// 仅刷新 MCP 配置
	if opts.Refresh {
		if _, err := mcp.FetchMcpConfig(); err != nil {
			return fmt.Errorf("MCP 后台配置刷新失败: %w", err)
		}
		fmt.Println("MCP 后台配置刷新成功")
		return nil
	}

	// 显示标题
	fmt.Println()
	fmt.Println("╔══════════════════════════════════════╗")
	fmt.Println("║     企业微信机器人初始化             ║")
	fmt.Println("╚══════════════════════════════════════╝")
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)

	// 获取 Bot ID
	botID := opts.BotID
	if botID == "" {
		fmt.Print("企业微信机器人 Bot ID: ")
		input, err := reader.ReadString('\n')
		if err != nil {
			return err
		}
		botID = strings.TrimSpace(input)
	}

	if botID == "" {
		return errors.New("Bot ID 不能为空")
	}

	// 获取 Bot Secret
	fmt.Print("企业微信机器人 Secret: ")
	// 尝试隐藏输入（ Unix 系统）
	var botSecret string
	if isTerminal() {
		botSecret = readPassword()
	} else {
		input, err := reader.ReadString('\n')
		if err != nil {
			return err
		}
		botSecret = strings.TrimSpace(input)
	}

	if botSecret == "" {
		return errors.New("Secret 不能为空")
	}

	// 创建 Bot 并保存
	bot := auth.NewBot(botID, botSecret)
	if err := auth.SetBotInfo(bot); err != nil {
		return fmt.Errorf("保存机器人信息失败: %w", err)
	}

	// 验证凭证
	fmt.Println("正在验证企业微信机器人凭证...")
	
	_, verifyErr := mcp.FetchMcpConfig()

	if verifyErr != nil {
		// 验证失败，回滚
		auth.ClearBotInfo()
		mcp.ClearMcpConfig()
		fmt.Println()
		fmt.Println("❌ 初始化失败")
		fmt.Println()
		return fmt.Errorf("验证企业微信机器人凭证失败: %w", verifyErr)
	}

	fmt.Println()
	fmt.Println("✅ 初始化完成！企业微信机器人凭证验证成功")
	fmt.Println()

	return nil
}

// isTerminal 检查是否为终端
func isTerminal() bool {
	fileInfo, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (fileInfo.Mode() & os.ModeCharDevice) != 0
}

// readPassword 读取密码（简化版）
func readPassword() string {
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}
