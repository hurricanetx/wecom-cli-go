package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/wecom/cli/internal/cmd"
	"github.com/wecom/cli/internal/config"
	"github.com/wecom/cli/internal/logging"
)

var (
	// Version 版本号 (由编译时注入)
	Version = "dev"
	// BuildTime 构建时间 (由编译时注入)
	BuildTime = "unknown"
)

func main() {
	// 初始化日志
	logging.InitLogging()
	defer logging.Close()

	// 创建根命令
	rootCmd := &cobra.Command{
		Use:   "wecom-cli",
		Short: "企业微信命令行工具",
		Long: `企业微信 CLI 工具，让人类和 AI Agent 都能在终端中操作企业微信。

支持通讯录、待办、会议、消息、日程、文档等核心业务域。`,
		Version: fmt.Sprintf("%s (built %s)", Version, BuildTime),
	}

	// 添加 init 命令
	initCmd := &cobra.Command{
		Use:   "init",
		Short: "初始化企业微信机器人配置",
		Long:  `交互式初始化企业微信机器人配置，包括 Bot ID 和 Secret 的设置。`,
		RunE: func(command *cobra.Command, args []string) error {
			opts := &cmd.InitOptions{
				BotID:   initBotID,
				Refresh: initRefresh,
			}
			return cmd.RunInit(opts)
		},
	}
	initCmd.Flags().StringVar(&initBotID, "bot-id", "", "企业微信机器人 Bot ID")
	initCmd.Flags().BoolVar(&initRefresh, "refresh", false, "仅刷新 MCP 后台配置")

	rootCmd.AddCommand(initCmd)

	// 为每个品类添加命令
	for _, category := range config.GetCategories() {
		cat := category // 复制变量避免闭包问题
		catCmd := &cobra.Command{
			Use:     cat.Name,
			Short:   cat.Description,
			Long:    cat.Description,
			Args:    cobra.ArbitraryArgs,
			DisableFlagParsing: true,
			RunE: func(command *cobra.Command, args []string) error {
				// 手动解析参数
				opts := &cmd.CallOptions{
					Category: cat.Name,
				}

				// 解析参数
				for i := 0; i < len(args); i++ {
					arg := args[i]
					// 检查帮助标志
					if arg == "-h" || arg == "--help" {
						opts.ShowHelp = true
						continue
					}
					// 第一个非标志参数是方法名
					if opts.Method == "" && !strings.HasPrefix(arg, "-") {
						opts.Method = arg
					} else if opts.Method != "" && opts.Args == "" {
						// 第二个非标志参数是 JSON 参数
						opts.Args = arg
					}
				}

				return cmd.RunCall(opts)
			},
		}
		rootCmd.AddCommand(catCmd)
	}

	// 执行命令
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}
}

var (
	initBotID   string
	initRefresh bool
)
