package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"wg-manager/pkg/routing"
)

// ForwardManagementExample 转发管理示例
func main() {
	fmt.Println("=== 转发管理示例 ===")
	fmt.Println("注意: 此示例需要root权限才能正常运行")

	// 创建上下文
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 1. 创建路由管理器
	manager, err := createRouteManager()
	if err != nil {
		log.Fatalf("创建路由管理器失败: %v", err)
	}
	defer func() {
		if err := manager.Shutdown(ctx); err != nil {
			log.Printf("关闭管理器失败: %v", err)
		}
	}()

	// 2. 启动管理器
	fmt.Println("启动路由管理器...")
	if err := manager.Start(ctx); err != nil {
		log.Fatalf("启动管理器失败: %v", err)
	}

	// 3. 获取转发管理器
	forwardManager := manager.GetForwardManager()
	if forwardManager == nil {
		log.Fatalf("无法获取转发管理器")
	}

	// 4. IP转发控制
	fmt.Println("\n=== IP转发控制 ===")

	// 检查当前IPv4转发状态
	ipv4Enabled, err := forwardManager.IsIPv4ForwardEnabled()
	if err != nil {
		log.Printf("检查IPv4转发状态失败: %v", err)
	} else {
		fmt.Printf("当前IPv4转发状态: %v\n", ipv4Enabled)
	}

	// 启用IPv4转发
	fmt.Println("启用IPv4转发...")
	if err := forwardManager.EnableIPv4Forward(); err != nil {
		log.Printf("启用IPv4转发失败: %v", err)
	} else {
		fmt.Println("  ✓ IPv4转发已启用")

		// 验证状态
		if enabled, err := forwardManager.IsIPv4ForwardEnabled(); err == nil {
			fmt.Printf("  验证: IPv4转发状态 = %v\n", enabled)
		}
	}

	// IPv6转发控制
	fmt.Println("\n启用IPv6转发...")
	if err := forwardManager.EnableIPv6Forward(); err != nil {
		log.Printf("启用IPv6转发失败: %v", err)
	} else {
		fmt.Println("  ✓ IPv6转发已启用")

		// 验证状态
		if enabled, err := forwardManager.IsIPv6ForwardEnabled(); err == nil {
			fmt.Printf("  验证: IPv6转发状态 = %v\n", enabled)
		}
	}

	// 5. 端口转发配置
	fmt.Println("\n=== 端口转发配置 ===")

	// 配置端口转发规则
	portForwards := []*routing.PortForwardConfig{
		{
			Protocol:      "tcp",
			SourcePort:    8080,
			TargetAddress: "192.168.1.100",
			TargetPort:    80,
			Interface:     "eth0",
			Comment:       "HTTP服务端口转发",
		},
		{
			Protocol:        "tcp",
			SourcePort:      2222,
			TargetAddress:   "192.168.1.101",
			TargetPort:      22,
			Interface:       "eth0",
			SourceAddresses: []string{"192.168.1.0/24"}, // 仅允许内网访问
			Comment:         "SSH服务端口转发(限内网)",
		},
		{
			Protocol:      "udp",
			SourcePort:    5353,
			TargetAddress: "192.168.1.1",
			TargetPort:    53,
			Interface:     "eth0",
			Comment:       "DNS服务端口转发",
		},
	}

	fmt.Printf("配置 %d 个端口转发规则:\n", len(portForwards))
	for i, pf := range portForwards {
		fmt.Printf("规则 %d: %s:%d -> %s:%d (%s)\n",
			i+1, pf.Interface, pf.SourcePort, pf.TargetAddress, pf.TargetPort, pf.Protocol)

		if err := forwardManager.AddPortForward(pf); err != nil {
			log.Printf("  添加端口转发失败: %v", err)
		} else {
			fmt.Printf("  ✓ 端口转发规则已添加\n")
		}
	}

	// 列出当前的端口转发规则
	fmt.Println("\n查询当前端口转发规则:")
	currentForwards, err := forwardManager.ListPortForwards()
	if err != nil {
		log.Printf("列出端口转发失败: %v", err)
	} else {
		fmt.Printf("当前有 %d 个端口转发规则:\n", len(currentForwards))
		for i, pf := range currentForwards {
			fmt.Printf("  %d. %s:%d -> %s:%d (%s)",
				i+1, pf.Interface, pf.SourcePort, pf.TargetAddress, pf.TargetPort, pf.Protocol)
			if pf.Comment != "" {
				fmt.Printf(" - %s", pf.Comment)
			}
			fmt.Println()
		}
	}

	// 6. NAT和Masquerade配置
	fmt.Println("\n=== NAT和Masquerade配置 ===")

	// 启用网络接口的masquerade
	fmt.Println("启用eth0接口的masquerade...")
	if err := forwardManager.EnableMasquerade("eth0"); err != nil {
		log.Printf("启用masquerade失败: %v", err)
	} else {
		fmt.Println("  ✓ Masquerade已启用")
	}

	// 配置特定网络的NAT
	fmt.Println("配置192.168.10.0/24网络的NAT...")
	if err := forwardManager.EnableNAT("192.168.10.0/24", "eth0"); err != nil {
		log.Printf("启用NAT失败: %v", err)
	} else {
		fmt.Println("  ✓ NAT规则已添加")
	}

	// 7. 接口间转发控制
	fmt.Println("\n=== 接口间转发控制 ===")

	// 启用特定接口间的转发
	fmt.Println("启用wg0到eth0的转发...")
	if err := forwardManager.EnableForwardBetweenInterfaces("wg0", "eth0"); err != nil {
		log.Printf("启用接口转发失败: %v", err)
	} else {
		fmt.Println("  ✓ 接口间转发已启用")
	}

	fmt.Println("启用eth0到wg0的转发...")
	if err := forwardManager.EnableForwardBetweenInterfaces("eth0", "wg0"); err != nil {
		log.Printf("启用接口转发失败: %v", err)
	} else {
		fmt.Println("  ✓ 反向转发已启用")
	}

	// 8. 演示高级转发场景
	fmt.Println("\n=== 高级转发场景演示 ===")
	demonstrateAdvancedForwarding(forwardManager)

	// 9. 等待一段时间，让用户观察效果
	fmt.Println("\n转发规则已配置完成，等待10秒...")
	fmt.Println("(在另一个终端可以使用 'iptables -t nat -L' 查看NAT规则)")
	time.Sleep(10 * time.Second)

	// 10. 清理配置
	fmt.Println("\n=== 清理配置 ===")

	// 删除端口转发规则
	fmt.Println("删除端口转发规则...")
	for _, pf := range portForwards {
		if err := forwardManager.DeletePortForward(pf); err != nil {
			log.Printf("删除端口转发失败: %v", err)
		}
	}

	// 禁用NAT
	fmt.Println("禁用NAT规则...")
	if err := forwardManager.DisableNAT("192.168.10.0/24", "eth0"); err != nil {
		log.Printf("禁用NAT失败: %v", err)
	}

	// 禁用masquerade
	fmt.Println("禁用masquerade...")
	if err := forwardManager.DisableMasquerade("eth0"); err != nil {
		log.Printf("禁用masquerade失败: %v", err)
	}

	// 禁用接口间转发
	fmt.Println("禁用接口间转发...")
	if err := forwardManager.DisableForwardBetweenInterfaces("wg0", "eth0"); err != nil {
		log.Printf("禁用接口转发失败: %v", err)
	}
	if err := forwardManager.DisableForwardBetweenInterfaces("eth0", "wg0"); err != nil {
		log.Printf("禁用反向转发失败: %v", err)
	}

	// 恢复IP转发设置(可选)
	fmt.Println("恢复IP转发设置...")
	if !ipv4Enabled {
		if err := forwardManager.DisableIPv4Forward(); err != nil {
			log.Printf("禁用IPv4转发失败: %v", err)
		}
	}

	fmt.Println("\n转发管理示例完成! ✓")
}

// demonstrateAdvancedForwarding 演示高级转发场景
func demonstrateAdvancedForwarding(fm routing.ForwardManager) {
	fmt.Println("配置VPN网关场景...")

	// 场景: 配置一个VPN网关，允许VPN客户端访问内网
	vpnForwards := []*routing.PortForwardConfig{
		{
			Protocol:      "udp",
			SourcePort:    51820,
			TargetAddress: "10.0.0.1", // VPN服务器内网地址
			TargetPort:    51820,
			Interface:     "eth0",
			Comment:       "WireGuard VPN端口转发",
		},
	}

	for _, pf := range vpnForwards {
		fmt.Printf("  添加VPN端口转发: %s:%d -> %s:%d\n",
			pf.Interface, pf.SourcePort, pf.TargetAddress, pf.TargetPort)

		if err := fm.AddPortForward(pf); err != nil {
			log.Printf("  添加VPN端口转发失败: %v", err)
		} else {
			fmt.Printf("  ✓ VPN端口转发已配置\n")
		}
	}

	// 为VPN客户端网络启用NAT
	if err := fm.EnableNAT("10.0.0.0/24", "eth0"); err != nil {
		log.Printf("  为VPN网络启用NAT失败: %v", err)
	} else {
		fmt.Printf("  ✓ VPN网络NAT已启用\n")
	}

	// 清理VPN配置
	fmt.Println("  清理VPN配置...")
	for _, pf := range vpnForwards {
		fm.DeletePortForward(pf)
	}
	fm.DisableNAT("10.0.0.0/24", "eth0")
}

// createRouteManager 创建路由管理器
func createRouteManager() (routing.RouteManager, error) {
	options := &routing.ManagerOptions{
		DefaultTable:      routing.DefaultTable,
		MetricsInterval:   60 * time.Second,
		EventBufferSize:   1000,
		EnableIPv4Forward: false, // 示例中手动控制转发
		EnableIPv6Forward: false,
		LogLevel:          "info",
		LogFile:           "",
	}

	return routing.NewRouteManager(options)
}
