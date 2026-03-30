# WeCom CLI Makefile
# 支持跨平台编译

# 变量定义
BINARY_NAME := wecom-cli
VERSION := 0.1.1
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')
GIT_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Go 编译参数
LDFLAGS := -ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME) -s -w"
GCFLAGS :=

# 输出目录
DIST_DIR := dist
BUILD_DIR := build

# 目标平台定义 (OS_ARCH)
# 格式: OS_ARCH: 输出后缀
PLATFORMS := darwin_amd64 darwin_arm64 linux_amd64 linux_arm64 windows_amd64
PLATFORM_NAMES := darwin-x64 darwin-arm64 linux-x64 linux-arm64 win32-x64

# 默认目标
.DEFAULT_GOAL := help

# 颜色定义
BLUE := \033[34m
GREEN := \033[32m
YELLOW := \033[33m
RED := \033[31m
RESET := \033[0m

.PHONY: help
help: ## 显示帮助信息
	@echo "$(BLUE)WeCom CLI 构建工具$(RESET)"
	@echo ""
	@echo "$(GREEN)使用方法:$(RESET)"
	@echo "  make [target]"
	@echo ""
	@echo "$(GREEN)可用目标:$(RESET)"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(YELLOW)%-20s$(RESET) %s\n", $$1, $$2}'

.PHONY: all
all: clean build-all ## 清理并构建所有平台

.PHONY: build
build: ## 为当前平台构建
	@echo "$(BLUE)Building for current platform...$(RESET)"
	go build $(LDFLAGS) -o $(BINARY_NAME) ./cmd/wecom-cli
	@echo "$(GREEN)✓ Built: ./$(BINARY_NAME)$(RESET)"

.PHONY: build-all
build-all: build-darwin-x64 build-darwin-arm64 build-linux-x64 build-linux-arm64 build-win32-x64 ## 构建所有支持的平台

.PHONY: build-darwin-x64
build-darwin-x64: ## 构建 macOS Intel 版本
	@echo "$(BLUE)Building for darwin/amd64...$(RESET)"
	@mkdir -p $(DIST_DIR)
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-darwin-x64 ./cmd/wecom-cli
	@echo "$(GREEN)✓ Built: $(DIST_DIR)/$(BINARY_NAME)-darwin-x64$(RESET)"

.PHONY: build-darwin-arm64
build-darwin-arm64: ## 构建 macOS Apple Silicon 版本
	@echo "$(BLUE)Building for darwin/arm64...$(RESET)"
	@mkdir -p $(DIST_DIR)
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-darwin-arm64 ./cmd/wecom-cli
	@echo "$(GREEN)✓ Built: $(DIST_DIR)/$(BINARY_NAME)-darwin-arm64$(RESET)"

.PHONY: build-linux-x64
build-linux-x64: ## 构建 Linux x64 版本
	@echo "$(BLUE)Building for linux/amd64...$(RESET)"
	@mkdir -p $(DIST_DIR)
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-linux-x64 ./cmd/wecom-cli
	@echo "$(GREEN)✓ Built: $(DIST_DIR)/$(BINARY_NAME)-linux-x64$(RESET)"

.PHONY: build-linux-arm64
build-linux-arm64: ## 构建 Linux ARM64 版本
	@echo "$(BLUE)Building for linux/arm64...$(RESET)"
	@mkdir -p $(DIST_DIR)
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-linux-arm64 ./cmd/wecom-cli
	@echo "$(GREEN)✓ Built: $(DIST_DIR)/$(BINARY_NAME)-linux-arm64$(RESET)"

.PHONY: build-win32-x64
build-win32-x64: ## 构建 Windows x64 版本
	@echo "$(BLUE)Building for windows/amd64...$(RESET)"
	@mkdir -p $(DIST_DIR)
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-win32-x64.exe ./cmd/wecom-cli
	@echo "$(GREEN)✓ Built: $(DIST_DIR)/$(BINARY_NAME)-win32-x64.exe$(RESET)"

.PHONY: install
install: ## 安装到 $GOPATH/bin 或 $HOME/go/bin
	@echo "$(BLUE)Installing wecom-cli...$(RESET)"
	go install $(LDFLAGS) ./cmd/wecom-cli
	@echo "$(GREEN)✓ Installed successfully$(RESET)"

.PHONY: uninstall
uninstall: ## 从 $GOPATH/bin 卸载
	@echo "$(BLUE)Uninstalling wecom-cli...$(RESET)"
	@rm -f $(GOPATH)/bin/$(BINARY_NAME) 2>/dev/null || true
	@rm -f $(HOME)/go/bin/$(BINARY_NAME) 2>/dev/null || true
	@echo "$(GREEN)✓ Uninstalled$(RESET)"

.PHONY: run
run: build ## 构建并运行
	./$(BINARY_NAME)

.PHONY: test
test: ## 运行所有测试
	@echo "$(BLUE)Running tests...$(RESET)"
	go test -v ./...

.PHONY: test-race
test-race: ## 运行带竞态检测的测试
	@echo "$(BLUE)Running tests with race detector...$(RESET)"
	go test -race -v ./...

.PHONY: coverage
coverage: ## 生成测试覆盖率报告
	@echo "$(BLUE)Generating coverage report...$(RESET)"
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)✓ Coverage report: coverage.html$(RESET)"

.PHONY: fmt
fmt: ## 格式化代码
	@echo "$(BLUE)Formatting code...$(RESET)"
	go fmt ./...

.PHONY: vet
vet: ## 运行 go vet 静态分析
	@echo "$(BLUE)Running go vet...$(RESET)"
	go vet ./...

.PHONY: lint
lint: ## 运行 golangci-lint (需先安装)
	@echo "$(BLUE)Running linter...$(RESET)"
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "$(YELLOW)Warning: golangci-lint not installed$(RESET)"; \
		echo "Install: brew install golangci-lint (macOS) or see https://golangci-lint.run/usage/install/"; \
	fi

.PHONY: check
check: fmt vet test ## 运行完整的代码检查 (fmt + vet + test)
	@echo "$(GREEN)✓ All checks passed$(RESET)"

.PHONY: deps
deps: ## 下载并整理依赖
	@echo "$(BLUE)Downloading dependencies...$(RESET)"
	go mod download
	go mod tidy
	@echo "$(GREEN)✓ Dependencies updated$(RESET)"

.PHONY: deps-update
deps-update: ## 更新依赖到最新版本
	@echo "$(BLUE)Updating dependencies...$(RESET)"
	go get -u ./...
	go mod tidy
	@echo "$(GREEN)✓ Dependencies updated$(RESET)"

.PHONY: clean
clean: ## 清理构建产物
	@echo "$(BLUE)Cleaning build artifacts...$(RESET)"
	@rm -rf $(DIST_DIR) $(BUILD_DIR) $(BINARY_NAME) coverage.out coverage.html
	@echo "$(GREEN)✓ Cleaned$(RESET)"

.PHONY: package
package: build-all ## 打包所有平台的二进制文件
	@echo "$(BLUE)Packaging binaries...$(RESET)"
	@mkdir -p $(DIST_DIR)/packages
	@for file in $(DIST_DIR)/$(BINARY_NAME)-*; do \
		if [ -f "$$file" ]; then \
			base=$$(basename $$file); \
			if [[ $$file == *.exe ]]; then \
				zip -j "$(DIST_DIR)/packages/$${base%.exe}.zip" "$$file" 2>/dev/null || true; \
			else \
				tar -czf "$(DIST_DIR)/packages/$${base}.tar.gz" -C $(DIST_DIR) "$$base" 2>/dev/null || true; \
			fi; \
		fi; \
	done
	@echo "$(GREEN)✓ Packages created in $(DIST_DIR)/packages/$(RESET)"

.PHONY: package-npm
package-npm: build-all ## 打包 NPM 平台包
	@echo "$(BLUE)Packaging for NPM...$(RESET)"
	@mkdir -p $(DIST_DIR)/npm
	@for platform in darwin-x64 darwin-arm64 linux-x64 linux-arm64 win32-x64; do \
		mkdir -p "$(DIST_DIR)/npm/@wecom/cli-$$platform/bin"; \
		if [ "$$platform" = "win32-x64" ]; then \
			cp "$(DIST_DIR)/$(BINARY_NAME)-$$platform.exe" "$(DIST_DIR)/npm/@wecom/cli-$$platform/bin/$(BINARY_NAME).exe" 2>/dev/null || true; \
		else \
			cp "$(DIST_DIR)/$(BINARY_NAME)-$$platform" "$(DIST_DIR)/npm/@wecom/cli-$$platform/bin/$(BINARY_NAME)" 2>/dev/null || true; \
		fi; \
		echo '{"name":"@wecom/cli-'$$platform'","version":"$(VERSION)","description":"WeCom CLI for '$$platform'","bin":{"wecom-cli":"./bin/wecom-cli'$(if $(filter win32-x64,$$platform),.exe,)'.exe"},"license":"MIT","os":["'$(echo $$platform | cut -d- -f1)'"],"cpu":["'$(echo $$platform | cut -d- -f2)'"]}' > "$(DIST_DIR)/npm/@wecom/cli-$$platform/package.json"; \
	done
	@echo "$(GREEN)✓ NPM packages created in $(DIST_DIR)/npm/$(RESET)"

.PHONY: dev
dev: ## 开发模式 (热重载，需安装 air)
	@if command -v air >/dev/null 2>&1; then \
		air; \
	else \
		echo "$(YELLOW)Installing air...$(RESET)"; \
		go install github.com/cosmtrek/air@latest; \
		air; \
	fi

.PHONY: verify
verify: ## 验证二进制文件
	@echo "$(BLUE)Verifying binaries...$(RESET)"
	@for file in $(DIST_DIR)/$(BINARY_NAME)-*; do \
		if [ -f "$$file" ]; then \
			echo "Verifying $$file..."; \
			file $$file; \
			if [[ $$file != *.exe ]]; then \
				chmod +x $$file; \
			fi; \
		fi; \
	done
	@echo "$(GREEN)✓ Verification complete$(RESET)"

.PHONY: version
version: ## 显示版本信息
	@echo "$(BLUE)WeCom CLI Build Info:$(RESET)"
	@echo "  Version:    $(VERSION)"
	@echo "  Build Time: $(BUILD_TIME)"
	@echo "  Git Commit: $(GIT_COMMIT)"
	@echo "  Go Version: $(shell go version)"
