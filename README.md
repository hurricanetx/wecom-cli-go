# WeCom CLI (Go 版本)

企业微信命令行工具，让人类和 AI Agent 都能在终端中操作企业微信。

这是原 Rust 版本的 Go 语言复刻实现，完全兼容所有功能。

## 特性

- **6大业务品类**: contact, todo, meeting, msg, schedule, doc
- **12个 Skill 功能**: 完整的 AI Agent 操作能力
- **安全存储**: AES-256-GCM 加密 + 系统密钥库 (macOS Keychain / Linux keyring)
- **跨平台**: 支持 macOS (Intel/Apple Silicon)、Linux、Windows
- **JSON-RPC**: 通过 MCP 协议与企业微信服务通信

## 安装

### 从源码构建

```bash
# 克隆仓库
git clone https://github.com/wecom/cli.git
cd wecom-cli-go

# 构建
go build -o wecom-cli ./cmd/wecom-cli

# 安装到 $GOPATH/bin
go install ./cmd/wecom-cli
```

### 交叉编译

```bash
# macOS AMD64
GOOS=darwin GOARCH=amd64 go build -o wecom-cli-darwin-x64 ./cmd/wecom-cli

# macOS ARM64 (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o wecom-cli-darwin-arm64 ./cmd/wecom-cli

# Linux AMD64
GOOS=linux GOARCH=amd64 go build -o wecom-cli-linux-x64 ./cmd/wecom-cli

# Windows AMD64
GOOS=windows GOARCH=amd64 go build -o wecom-cli-win32-x64.exe ./cmd/wecom-cli
```

## 使用方法

### 初始化

```bash
# 交互式初始化
wecom-cli init

# 使用命令行参数
wecom-cli init --bot-id "your_bot_id"

# 刷新 MCP 配置
wecom-cli init --refresh
```

### 命令结构

```
wecom-cli <category> <method> [json_args]
```

### 示例

```bash
# 通讯录查询
wecom-cli contact get_userlist '{}'

# 待办列表
wecom-cli todo get_todo_list '{"limit": 10}'
wecom-cli todo create_todo '{"content": "完成文档"}'

# 会议管理
wecom-cli meeting list_user_meetings '{"begin_datetime": "2026-03-01"}'
wecom-cli meeting create_meeting '{"title": "周会", "start_time": "2026-04-01 10:00:00"}'

# 消息处理
wecom-cli msg get_msg_chat_list '{}'
wecom-cli msg send_message '{"chat_type": 1, "chatid": "zhangsan", "msgtype": "text", "text": {"content": "hello"}}'
wecom-cli msg get_msg_media '{"media_id": "xxx"}'

# 日程查询
wecom-cli schedule get_schedule_list_by_range '{"start_datetime": "2026-03-01", "end_datetime": "2026-03-31"}'

# 文档管理
wecom-cli doc create_doc '{"doc_type": "doc", "doc_name": "会议纪要"}'
wecom-cli doc smartsheet_get_records '{"docid": "xxx", "sheet_id": "xxx"}'
```

### 查看帮助

```bash
# 显示品类工具列表
wecom-cli contact -h
wecom-cli contact --help

# 显示特定工具帮助
wecom-cli contact get_userlist -h
```

## 环境变量

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| `WECOM_CLI_CONFIG_DIR` | 配置目录 | `~/.config/wecom` |
| `WECOM_CLI_TMP_DIR` | 临时目录 | 系统 temp/wecom |
| `WECOM_CLI_LOG_LEVEL` | 日志级别 (debug, info, warn, error) | - |
| `WECOM_CLI_LOG_FILE` | 日志文件目录 | - |
| `WECOM_CLI_MCP_CONFIG_ENDPOINT` | MCP 配置端点 | `https://qyapi.weixin.qq.com/cgi-bin/aibot/cli/get_mcp_config` |

## 项目结构

```
wecom-cli-go/
├── cmd/wecom-cli/main.go      # 程序入口
├── internal/
│   ├── auth/                   # Bot 认证管理
│   ├── cmd/                    # 命令实现 (init, call)
│   ├── config/                 # 品类配置
│   ├── constants/              # 常量与环境变量
│   ├── crypto/                 # AES-256-GCM 加密
│   ├── fsutil/                 # 文件工具
│   ├── help/                   # 帮助系统
│   ├── jsonrpc/                # JSON-RPC 客户端
│   ├── logging/                # 日志系统
│   ├── media/                  # 媒体文件处理
│   └── mcp/                    # MCP 配置获取
├── bin/wecom.js               # Node.js 包装器
├── go.mod                     # Go 模块配置
└── package.json               # NPM 包配置
```

## 与原 Rust 版本的差异

| 方面 | Rust 版本 | Go 版本 |
|------|-----------|---------|
| 语言 | Rust 2024 | Go 1.23+ |
| CLI 框架 | clap | cobra |
| HTTP 客户端 | reqwest | net/http |
| 异步 | tokio | goroutine |
| 加密 | aes-gcm | crypto/aes |
| 密钥库 | keyring | 99designs/keyring |

### 功能等价性
- ✅ 所有 6 大品类完全支持
- ✅ 所有 12 个 Skill 功能完全支持
- ✅ 相同的加密强度 (AES-256-GCM)
- ✅ 相同的命令行接口
- ✅ 相同的配置文件格式
- ✅ 相同的错误信息和行为

## 技术亮点

### 安全设计
1. **AES-256-GCM 加密**: 所有敏感数据加密存储
2. **系统密钥库**: 优先使用 macOS Keychain / Linux keyring
3. **文件回退**: 密钥库不可用时使用加密文件
4. **原子写入**: 使用临时文件 + 重命名，避免数据损坏

### MCP 协议
1. **动态配置获取**: 自动获取 MCP 服务端点配置
2. **本地缓存**: 缓存 MCP 配置减少网络请求
3. **SHA-256 签名**: 请求签名验证
4. **自动刷新**: 支持手动刷新配置

### JSON-RPC 通信
1. **标准协议**: JSON-RPC 2.0
2. **工具发现**: 动态获取工具列表
3. **媒体拦截**: 自动下载媒体文件
4. **超时控制**: 针对不同接口设置不同超时

## 许可证

MIT License
