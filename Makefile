# WireGuard 管理库 Makefile

.PHONY: help test test-race test-coverage demo clean lint vet fmt deps

# 默认目标
help:
	@echo "WireGuard 管理库构建工具"
	@echo ""
	@echo "可用命令:"
	@echo "  test        - 运行所有测试"
	@echo "  test-race   - 运行竞态检测测试"
	@echo "  test-coverage - 生成测试覆盖率报告"
	@echo "  demo        - 运行功能演示"
	@echo "  lint        - 运行代码检查"
	@echo "  vet         - 运行go vet"
	@echo "  fmt         - 格式化代码"
	@echo "  deps        - 安装依赖"
	@echo "  clean       - 清理构建文件"

# 运行测试
test:
	@echo "运行测试..."
	@CGO_ENABLED=1 go test ./pkg/wireguard/... -v

# 运行竞态检测测试
test-race:
	@echo "运行竞态检测测试..."
	@CGO_ENABLED=1 go test ./pkg/wireguard/... -race

# 生成测试覆盖率报告
test-coverage:
	@echo "生成测试覆盖率报告..."
	@CGO_ENABLED=1 go test ./pkg/wireguard/... -coverprofile=coverage.out
	@go tool cover -html=coverage.out -o coverage.html
	@echo "覆盖率报告已生成: coverage.html"

# 运行功能演示
demo:
	@echo "运行WireGuard库功能演示..."
	@go run examples/simulation/main.go

# 代码检查
lint:
	@echo "运行代码检查..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./pkg/wireguard/...; \
	else \
		echo "golangci-lint 未安装，跳过代码检查"; \
	fi

# go vet检查
vet:
	@echo "运行 go vet..."
	@go vet ./pkg/wireguard/...

# 格式化代码
fmt:
	@echo "格式化代码..."
	@go fmt ./pkg/wireguard/...

# 安装依赖
deps:
	@echo "安装依赖..."
	@go mod download
	@go mod tidy

# 清理构建文件
clean:
	@echo "清理构建文件..."
	@rm -f coverage.out coverage.html
	@rm -rf /tmp/wireguard-*
	@go clean -cache
	@go clean -testcache

# 构建示例程序
build-examples:
	@echo "构建示例程序..."
	@mkdir -p bin
	@go build -o bin/wireguard-demo examples/simulation/main.go
	@echo "示例程序已构建: bin/wireguard-demo"

# 安装开发工具
install-tools:
	@echo "安装开发工具..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "开发工具安装完成"

# 运行完整的检查流程
check: deps vet fmt test test-race
	@echo "所有检查完成 ✅"
