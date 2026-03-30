package jsonrpc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/wecom/cli/internal/mcp"
)

const (
	// DefaultTimeout 默认请求超时
	DefaultTimeout = 30 * time.Second
	// MediaTimeout 媒体请求超时
	MediaTimeout = 120 * time.Second
)

// JsonRpcRequest JSON-RPC 请求
type JsonRpcRequest struct {
	JSONRPC string          `json:"jsonrpc"` // "2.0"
	ID      string          `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// JsonRpcResponse JSON-RPC 响应
type JsonRpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      string          `json:"id,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *RpcError       `json:"error,omitempty"`
}

// RpcError JSON-RPC 错误
type RpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *RpcError) Error() string {
	return fmt.Sprintf("JSON-RPC error %d: %s", e.Code, e.Message)
}

// Send 发送 JSON-RPC 请求到 MCP 端点
func Send(category, method string, params interface{}, timeout time.Duration) (json.RawMessage, error) {
	// 获取 MCP URL
	mcpURL, err := mcp.GetMcpURL(category)
	if err != nil {
		return nil, err
	}

	// 构建请求
	var paramsRaw json.RawMessage
	if params != nil {
		paramsRaw, err = json.Marshal(params)
		if err != nil {
			return nil, err
		}
	}

	req := JsonRpcRequest{
		JSONRPC: "2.0",
		ID:      mcp.GenReqID("mcp_rpc"),
		Method:  method,
		Params:  paramsRaw,
	}

	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	// 设置超时
	if timeout == 0 {
		timeout = DefaultTimeout
	}

	// 发送请求
	httpReq, err := http.NewRequest("POST", mcpURL, bytes.NewReader(jsonData))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(httpReq)
	if err != nil {
		if errors.Is(err, http.ErrHandlerTimeout) || errors.Is(err, context.DeadlineExceeded) {
			return nil, fmt.Errorf("MCP 请求超时 (%v)", timeout)
		}
		return nil, fmt.Errorf("MCP 网络请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("MCP 请求失败 (HTTP %d)", resp.StatusCode)
	}

	// 解析响应
	var rpcResp JsonRpcResponse
	if err := json.NewDecoder(resp.Body).Decode(&rpcResp); err != nil {
		return nil, err
	}

	if rpcResp.Error != nil {
		return nil, rpcResp.Error
	}

	return rpcResp.Result, nil
}
