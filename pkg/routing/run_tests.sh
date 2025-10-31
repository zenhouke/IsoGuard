#!/bin/bash

# Routing包测试运行脚本
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"

echo "=========================================="
echo "WireGuard Manager - Routing Package Tests"
echo "=========================================="

# 检查运行权限
check_permissions() {
    if [[ $EUID -eq 0 ]]; then
        echo "✓ Running as root - full integration tests available"
        return 0
    else
        echo "⚠ Running as non-root - integration tests will be skipped"
        return 1
    fi
}

# 显示使用说明
show_usage() {
    cat << EOF

Usage: $0 [OPTIONS]

Options:
    -a, --all           Run all tests (unit + integration)
    -u, --unit          Run unit tests only
    -i, --integration   Run integration tests only  
    -b, --benchmark     Run benchmark tests
    -c, --coverage      Run tests with coverage
    -v, --verbose       Enable verbose output
    -s, --short         Run tests in short mode
    -h, --help          Show this help message

Examples:
    $0 -a               # Run all tests
    $0 -u -c            # Run unit tests with coverage
    $0 -i -v            # Run integration tests with verbose output
    $0 -b               # Run benchmark tests
    
Note: Integration tests require root privileges for network operations.

EOF
}

# 解析命令行参数
UNIT_TESTS=false
INTEGRATION_TESTS=false
BENCHMARK_TESTS=false
COVERAGE=false
VERBOSE=false
SHORT=false
ALL_TESTS=false

while [[ $# -gt 0 ]]; do
    case $1 in
        -a|--all)
            ALL_TESTS=true
            shift
            ;;
        -u|--unit)
            UNIT_TESTS=true
            shift
            ;;
        -i|--integration)
            INTEGRATION_TESTS=true
            shift
            ;;
        -b|--benchmark)
            BENCHMARK_TESTS=true
            shift
            ;;
        -c|--coverage)
            COVERAGE=true
            shift
            ;;
        -v|--verbose)
            VERBOSE=true
            shift
            ;;
        -s|--short)
            SHORT=true
            shift
            ;;
        -h|--help)
            show_usage
            exit 0
            ;;
        *)
            echo "Unknown option: $1"
            show_usage
            exit 1
            ;;
    esac
done

# 如果没有指定任何测试类型，默认运行单元测试
if [[ "$ALL_TESTS" == false && "$UNIT_TESTS" == false && "$INTEGRATION_TESTS" == false && "$BENCHMARK_TESTS" == false ]]; then
    UNIT_TESTS=true
fi

# 如果指定了all，启用所有测试
if [[ "$ALL_TESTS" == true ]]; then
    UNIT_TESTS=true
    INTEGRATION_TESTS=true
    BENCHMARK_TESTS=true
fi

# 构建测试命令
build_test_cmd() {
    local cmd="go test"
    
    if [[ "$VERBOSE" == true ]]; then
        cmd="$cmd -v"
    fi
    
    if [[ "$SHORT" == true ]]; then
        cmd="$cmd -short"
    fi
    
    if [[ "$COVERAGE" == true ]]; then
        cmd="$cmd -coverprofile=coverage.out -covermode=atomic"
    fi
    
    echo "$cmd"
}

# 运行单元测试
run_unit_tests() {
    echo ""
    echo "===================="
    echo "Running Unit Tests"
    echo "===================="
    
    local cmd=$(build_test_cmd)
    cmd="$cmd -run '^Test[^I].*' ."  # 排除TestIntegration
    
    echo "Command: $cmd"
    echo ""
    
    eval $cmd
    
    if [[ $? -eq 0 ]]; then
        echo "✓ Unit tests passed"
    else
        echo "✗ Unit tests failed"
        return 1
    fi
}

# 运行集成测试
run_integration_tests() {
    echo ""
    echo "=========================="
    echo "Running Integration Tests"
    echo "=========================="
    
    if ! check_permissions; then
        echo "⚠ Root privileges required for integration tests"
        echo "  Run with sudo to execute integration tests"
        return 0
    fi
    
    local cmd=$(build_test_cmd)
    cmd="$cmd -run TestIntegration ."
    
    echo "Command: $cmd"
    echo ""
    
    eval $cmd
    
    if [[ $? -eq 0 ]]; then
        echo "✓ Integration tests passed"
    else
        echo "✗ Integration tests failed"
        return 1
    fi
}

# 运行基准测试
run_benchmark_tests() {
    echo ""
    echo "======================"
    echo "Running Benchmark Tests"
    echo "======================"
    
    local cmd="go test -bench=. -benchmem"
    
    if [[ "$VERBOSE" == true ]]; then
        cmd="$cmd -v"
    fi
    
    echo "Command: $cmd"
    echo ""
    
    eval $cmd
    
    if [[ $? -eq 0 ]]; then
        echo "✓ Benchmark tests completed"
    else
        echo "✗ Benchmark tests failed"
        return 1
    fi
}

# 生成覆盖率报告
generate_coverage_report() {
    if [[ "$COVERAGE" == true && -f "coverage.out" ]]; then
        echo ""
        echo "========================="
        echo "Coverage Report"
        echo "========================="
        
        go tool cover -func=coverage.out
        
        echo ""
        echo "To view HTML coverage report, run:"
        echo "  go tool cover -html=coverage.out -o coverage.html"
        echo "  open coverage.html"
    fi
}

# 主执行流程
main() {
    echo "Test configuration:"
    echo "  Unit tests:        $UNIT_TESTS"
    echo "  Integration tests: $INTEGRATION_TESTS" 
    echo "  Benchmark tests:   $BENCHMARK_TESTS"
    echo "  Coverage:          $COVERAGE"
    echo "  Verbose:           $VERBOSE"
    echo "  Short mode:        $SHORT"
    echo ""
    
    # 检查权限状态
    check_permissions || true
    
    # 确保在正确的目录
    cd "$SCRIPT_DIR"
    
    # 更新依赖
    echo "Updating dependencies..."
    go mod tidy
    
    local failed=false
    
    # 运行单元测试
    if [[ "$UNIT_TESTS" == true ]]; then
        run_unit_tests || failed=true
    fi
    
    # 运行集成测试
    if [[ "$INTEGRATION_TESTS" == true ]]; then
        run_integration_tests || failed=true
    fi
    
    # 运行基准测试
    if [[ "$BENCHMARK_TESTS" == true ]]; then
        run_benchmark_tests || failed=true
    fi
    
    # 生成覆盖率报告
    generate_coverage_report
    
    echo ""
    echo "=========================================="
    if [[ "$failed" == true ]]; then
        echo "Some tests failed ✗"
        exit 1
    else
        echo "All tests completed successfully ✓"
        exit 0
    fi
}

# 运行主函数
main "$@" 