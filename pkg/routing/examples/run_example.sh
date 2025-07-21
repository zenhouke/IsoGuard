#!/bin/bash

# Routing Examples Runner
# 路由包示例运行器

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 检查权限
check_root() {
    if [[ $EUID -ne 0 ]]; then
        echo -e "${RED}错误: 此脚本需要root权限才能运行${NC}"
        echo "请使用 sudo 运行: sudo $0"
        exit 1
    fi
}

# 显示菜单
show_menu() {
    echo -e "${BLUE}=================================${NC}"
    echo -e "${BLUE}    Routing 包示例选择器${NC}"
    echo -e "${BLUE}=================================${NC}"
    echo ""
    echo "请选择要运行的示例:"
    echo ""
    echo -e "${GREEN}1.${NC} 基本路由管理示例"
    echo "   - 路由增删改查"
    echo "   - 路由规则管理"
    echo "   - 默认路由操作"
    echo ""
    echo -e "${GREEN}2.${NC} 转发管理示例"
    echo "   - IP转发控制"
    echo "   - 端口转发配置"
    echo "   - NAT和Masquerade"
    echo ""
    echo -e "${GREEN}3.${NC} WireGuard完整应用示例"
    echo "   - VPN服务器配置"
    echo "   - 客户端路由管理"
    echo "   - 策略路由规则"
    echo ""
    echo -e "${GREEN}4.${NC} 查看示例代码"
    echo -e "${GREEN}5.${NC} 清理网络配置"
    echo -e "${GREEN}6.${NC} 系统网络状态检查"
    echo -e "${GREEN}0.${NC} 退出"
    echo ""
}

# 运行基本路由管理示例
run_basic_example() {
    echo -e "${YELLOW}正在运行基本路由管理示例...${NC}"
    echo ""
    if [[ -f "basic_route/basic_route_management.go" ]]; then
        cd basic_route && go run basic_route_management.go && cd ..
    elif [[ -f "basic_route_management.go" ]]; then
        go run basic_route_management.go
    else
        echo -e "${RED}错误: 找不到 basic_route_management.go${NC}"
    fi
}

# 运行转发管理示例
run_forward_example() {
    echo -e "${YELLOW}正在运行转发管理示例...${NC}"
    echo ""
    if [[ -f "forward/forward_management.go" ]]; then
        cd forward && go run forward_management.go && cd ..
    elif [[ -f "forward_management.go" ]]; then
        go run forward_management.go
    else
        echo -e "${RED}错误: 找不到 forward_management.go${NC}"
    fi
}

# 运行WireGuard示例
run_wireguard_example() {
    echo -e "${YELLOW}正在运行WireGuard完整应用示例...${NC}"
    echo ""
    if [[ -f "wireguard/wireguard_complete.go" ]]; then
        cd wireguard && go run wireguard_complete.go && cd ..
    elif [[ -f "wireguard_complete.go" ]]; then
        go run wireguard_complete.go
    else
        echo -e "${RED}错误: 找不到 wireguard_complete.go${NC}"
    fi
}

# 查看示例代码
view_code() {
    echo ""
    echo "可用的示例文件:"
    echo ""
    
    if [[ -f "basic_route/basic_route_management.go" ]]; then
        echo -e "${GREEN}✓${NC} basic_route/basic_route_management.go - 基本路由管理"
        lines=$(wc -l < basic_route/basic_route_management.go)
        echo "  文件大小: $lines 行"
    fi
    
    if [[ -f "forward/forward_management.go" ]]; then
        echo -e "${GREEN}✓${NC} forward/forward_management.go - 转发管理"
        lines=$(wc -l < forward/forward_management.go)
        echo "  文件大小: $lines 行"
    fi
    
    if [[ -f "wireguard/wireguard_complete.go" ]]; then
        echo -e "${GREEN}✓${NC} wireguard/wireguard_complete.go - WireGuard完整应用"
        lines=$(wc -l < wireguard/wireguard_complete.go)
        echo "  文件大小: $lines 行"
    fi
    
    if [[ -f "namespace_route/namespace_routing.go" ]]; then
        echo -e "${GREEN}✓${NC} namespace_route/namespace_routing.go - 命名空间路由"
        lines=$(wc -l < namespace_route/namespace_routing.go)
        echo "  文件大小: $lines 行"
    fi
    
    echo ""
    echo "示例目录结构:"
    echo "  basic_route/     - 基本路由管理示例"
    echo "  forward/         - 转发管理示例"
    echo "  wireguard/       - WireGuard完整应用示例"
    echo "  namespace_route/ - 命名空间路由示例"
    echo ""
    read -p "输入文件路径查看代码 (按回车返回菜单): " filename
    
    if [[ -n "$filename" && -f "$filename" ]]; then
        echo ""
        echo -e "${BLUE}=== $filename ===${NC}"
        head -50 "$filename"
        echo ""
        echo -e "${YELLOW}(显示前50行，完整代码请直接查看文件)${NC}"
    fi
}

# 清理网络配置
cleanup_network() {
    echo -e "${YELLOW}正在清理网络配置...${NC}"
    echo ""
    
    # 询问用户确认
    read -p "这将清理系统中的测试网络配置，是否继续? (y/N): " confirm
    if [[ ! "$confirm" =~ ^[Yy]$ ]]; then
        echo "取消清理操作"
        return
    fi
    
    echo "清理测试路由..."
    
    # 清理可能的测试路由
    test_networks=(
        "192.168.10.0/24"
        "192.168.100.0/24" 
        "192.168.200.0/24"
        "10.0.0.0/24"
        "10.10.0.0/24"
        "10.11.0.0/24"
        "172.16.0.0/24"
    )
    
    for network in "${test_networks[@]}"; do
        if ip route show | grep -q "$network"; then
            echo "  删除路由: $network"
            ip route del "$network" 2>/dev/null || true
        fi
    done
    
    echo "清理测试规则..."
    
    # 清理优先级在1000以上的测试规则
    ip rule show | grep -E "10[0-9]{2}:" | while read line; do
        priority=$(echo "$line" | cut -d: -f1)
        if [[ "$priority" -ge 1000 ]]; then
            echo "  删除规则: 优先级 $priority"
            ip rule del priority "$priority" 2>/dev/null || true
        fi
    done
    
    echo "清理iptables测试规则..."
    
    # 清理NAT表中的测试规则
    iptables -t nat -L | grep -q "10\.0\.0\.0/24" && {
        echo "  清理VPN NAT规则"
        iptables -t nat -D POSTROUTING -s 10.0.0.0/24 -o eth0 -j MASQUERADE 2>/dev/null || true
    }
    
    # 清理端口转发规则
    for port in 8080 2222 5353; do
        if iptables -t nat -L | grep -q ":$port "; then
            echo "  清理端口 $port 的转发规则"
            iptables -t nat -D PREROUTING -p tcp --dport "$port" -j DNAT 2>/dev/null || true
            iptables -t nat -D PREROUTING -p udp --dport "$port" -j DNAT 2>/dev/null || true
        fi
    done
    
    echo -e "${GREEN}网络配置清理完成${NC}"
}

# 检查系统网络状态
check_network_status() {
    echo -e "${YELLOW}检查系统网络状态...${NC}"
    echo ""
    
    echo -e "${BLUE}=== 网络接口 ===${NC}"
    ip link show | grep -E "^[0-9]+:" | head -5
    
    echo ""
    echo -e "${BLUE}=== 路由表 (主表前10条) ===${NC}"
    ip route show | head -10
    
    echo ""
    echo -e "${BLUE}=== 路由规则 (前10条) ===${NC}"
    ip rule show | head -10
    
    echo ""
    echo -e "${BLUE}=== IP转发状态 ===${NC}"
    echo -n "IPv4转发: "
    if [[ $(cat /proc/sys/net/ipv4/ip_forward) -eq 1 ]]; then
        echo -e "${GREEN}启用${NC}"
    else
        echo -e "${RED}禁用${NC}"
    fi
    
    echo -n "IPv6转发: "
    if [[ $(cat /proc/sys/net/ipv6/conf/all/forwarding) -eq 1 ]]; then
        echo -e "${GREEN}启用${NC}"
    else
        echo -e "${RED}禁用${NC}"
    fi
    
    echo ""
    echo -e "${BLUE}=== iptables NAT规则数量 ===${NC}"
    nat_rules=$(iptables -t nat -L | wc -l)
    echo "NAT表规则数: $nat_rules"
    
    echo ""
    echo -e "${BLUE}=== 当前进程中的Go程序 ===${NC}"
    pgrep -f "go run" | while read pid; do
        echo "PID: $pid - $(ps -p $pid -o cmd --no-headers)"
    done || echo "无运行中的Go程序"
}

# 主函数
main() {
    # 检查root权限
    check_root
    
    while true; do
        clear
        show_menu
        
        read -p "请输入选择 (0-6): " choice
        
        case $choice in
            1)
                run_basic_example
                ;;
            2)
                run_forward_example
                ;;
            3) 
                run_wireguard_example
                ;;
            4)
                view_code
                ;;
            5)
                cleanup_network
                ;;
            6)
                check_network_status
                ;;
            0)
                echo -e "${GREEN}感谢使用 Routing 包示例!${NC}"
                exit 0
                ;;
            *)
                echo -e "${RED}无效选择，请输入 0-6${NC}"
                ;;
        esac
        
        echo ""
        read -p "按回车键继续..." dummy
    done
}

# 运行主函数
main "$@" 