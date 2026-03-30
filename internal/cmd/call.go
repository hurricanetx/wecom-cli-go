package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/wecom/cli/internal/config"
	"github.com/wecom/cli/internal/help"
	"github.com/wecom/cli/internal/jsonrpc"
	"github.com/wecom/cli/internal/media"
)

// CallOptions call 命令选项
type CallOptions struct {
	Category string
	Method   string
	Args     string
	ShowHelp bool
}

// RunCall 运行 call 命令
func RunCall(opts *CallOptions) error {
	// 验证品类有效性
	if !config.IsValidCategory(opts.Category) {
		return fmt.Errorf("无效的品类: %s", opts.Category)
	}

	// 显示品类工具列表
	if opts.ShowHelp && opts.Method == "" {
		return help.ShowCategoryTools(opts.Category)
	}

	// 显示特定工具帮助
	if opts.ShowHelp && opts.Method != "" {
		return help.ShowToolHelp(opts.Category, opts.Method)
	}

	// 如果没有提供方法，显示品类帮助
	if opts.Method == "" {
		return help.ShowCategoryTools(opts.Category)
	}

	// 如果没有提供参数，显示工具帮助
	if opts.Args == "" {
		return help.ShowToolHelp(opts.Category, opts.Method)
	}

	// 解析参数
	var parsedArgs map[string]interface{}
	if err := json.Unmarshal([]byte(opts.Args), &parsedArgs); err != nil {
		return fmt.Errorf("参数 JSON 解析失败: %w", err)
	}

	// 构建请求参数
	params := map[string]interface{}{
		"name":      opts.Method,
		"arguments": parsedArgs,
	}

	// 设置超时
	timeout := jsonrpc.DefaultTimeout
	if opts.Method == "get_msg_media" {
		timeout = jsonrpc.MediaTimeout
	}

	// 发送请求
	result, err := jsonrpc.Send(opts.Category, "tools/call", params, timeout)
	if err != nil {
		return err
	}

	// 如果是 get_msg_media，拦截处理媒体文件
	if opts.Method == "get_msg_media" {
		result, err = media.InterceptMediaResponse(result)
		if err != nil {
			return fmt.Errorf("媒体处理失败: %w", err)
		}
	}

	// 输出结果
	var output map[string]interface{}
	if err := json.Unmarshal(result, &output); err != nil {
		// 不是对象，直接输出原始 JSON
		fmt.Println(string(result))
		return nil
	}

	// 美化输出
	prettyJSON, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		fmt.Println(string(result))
		return nil
	}
	fmt.Println(string(prettyJSON))

	return nil
}
