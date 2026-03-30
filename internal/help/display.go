package help

import (
	"encoding/json"
	"fmt"

	"github.com/wecom/cli/internal/config"
	"github.com/wecom/cli/internal/jsonrpc"
)

// toolsCache 工具列表缓存
type toolsCache struct {
	data map[string][]map[string]interface{}
}

var cache = &toolsCache{
	data: make(map[string][]map[string]interface{}),
}

// ShowCategoryTools 显示品类工具列表
func ShowCategoryTools(category string) error {
	// 通过 JSON-RPC 获取工具列表
	result, err := jsonrpc.Send(category, "tools/list", nil, 0)
	if err != nil {
		return fmt.Errorf("无法获取 %s 品类的工具列表: %w", category, err)
	}

	var response struct {
		Tools []map[string]interface{} `json:"tools"`
	}
	if err := json.Unmarshal(result, &response); err != nil {
		return err
	}

	// 存入缓存
	cache.data[category] = response.Tools

	// 获取品类描述
	var categoryDesc string
	for _, cat := range config.GetCategories() {
		if cat.Name == category {
			categoryDesc = cat.Description
			break
		}
	}

	// 打印帮助信息
	fmt.Printf("# %s %s\n\n", category, categoryDesc)
	fmt.Println("使用方式:")
	fmt.Println("    wecom-cli <category> <method> [json_args]")
	fmt.Println()
	fmt.Println("选项:")
	fmt.Println("    -h, --help        显示详细的工具 schema 信息")
	fmt.Println()

	for _, tool := range response.Tools {
		name, _ := tool["name"].(string)
		if name == "" {
			continue
		}
		fmt.Println()
		fmt.Printf("## %s\n", name)
		if desc, ok := tool["description"].(string); ok && desc != "" {
			fmt.Println()
			fmt.Println(desc)
		}
	}

	return nil
}

// ShowToolHelp 显示特定工具的详细帮助
func ShowToolHelp(category, toolName string) error {
	// 先从缓存获取
	tools, ok := cache.data[category]
	if !ok {
		// 缓存未命中，重新获取
		result, err := jsonrpc.Send(category, "tools/list", nil, 0)
		if err != nil {
			return fmt.Errorf("无法获取 %s 品类的工具列表: %w", category, err)
		}

		var response struct {
			Tools []map[string]interface{} `json:"tools"`
		}
		if err := json.Unmarshal(result, &response); err != nil {
			return err
		}
		tools = response.Tools
		cache.data[category] = tools
	}

	// 查找特定工具
	var targetTool map[string]interface{}
	for _, tool := range tools {
		name, _ := tool["name"].(string)
		if name == toolName {
			targetTool = tool
			break
		}
	}

	if targetTool == nil {
		fmt.Printf("未找到工具: %s 在品类 %s 中\n", toolName, category)
		return nil
	}

	// 打印工具帮助
	fmt.Printf("# %s - %s\n\n", category, toolName)

	if desc, ok := targetTool["description"].(string); ok && desc != "" {
		fmt.Println("## 描述")
		fmt.Println(desc)
		fmt.Println()
	}

	if inputSchema, ok := targetTool["inputSchema"]; ok {
		fmt.Println("## 输入参数")
		fmt.Println("```json")
		schemaJSON, _ := json.MarshalIndent(inputSchema, "", "  ")
		fmt.Println(string(schemaJSON))
		fmt.Println("```")
		fmt.Println()
	}

	if parameters, ok := targetTool["parameters"]; ok {
		fmt.Println("## 参数")
		fmt.Println("```json")
		paramsJSON, _ := json.MarshalIndent(parameters, "", "  ")
		fmt.Println(string(paramsJSON))
		fmt.Println("```")
	}

	return nil
}
