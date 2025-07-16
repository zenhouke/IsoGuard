package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	"wg-manager/pkg/routing"
)

// WireGuardCompleteExample WireGuard完整应用示例
func main() {
	fmt.Println("=== WireGuard VPN 服务器路由配置示例 ===")
	fmt.Println("此示例演示如何为WireGuard VPN服务器配置完整的路由和转发规则")
	fmt.Println("注意: 此示例需要root权限才能正常运行")

	// 创建上下文
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// VPN配置参数
	vpnConfig := VPNConfig{
		VPNInterface:      "wg0",
		VPNNetwork:        "10.0.0.0/24",
		VPNServerIP:       "10.0.0.1/24",
		ExternalInterface: "eth0",
		VPNPort:           51820,
		InternalNetworks:  []string{"192.168.1.0/24", "192.168.2.0/24"},
	}

	// 1. 创建路由管理器
	manager, err := createVPNRouteManager()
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

	// 3. 配置VPN服务器路由
	fmt.Println("\n=== 配置VPN服务器路由 ===")
	if err := setupVPNServerRouting(ctx, manager, vpnConfig); err != nil {
		log.Fatalf("配置VPN服务器路由失败: %v", err)
	}

	// 4. 配置转发规则
	fmt.Println("\n=== 配置转发规则 ===")
	if err := setupVPNForwarding(manager.GetForwardManager(), vpnConfig); err != nil {
		log.Fatalf("配置转发规则失败: %v", err)
	}

	// 5. 配置策略路由
	fmt.Println("\n=== 配置策略路由 ===")
	if err := setupPolicyRouting(ctx, manager, vpnConfig); err != nil {
		log.Printf("配置策略路由失败: %v", err)
	}

	// 6. 配置客户端路由示例
	fmt.Println("\n=== 配置客户端路由示例 ===")
	setupClientRoutes(ctx, manager, vpnConfig)

	// 7. 显示当前配置
	fmt.Println("\n=== 当前配置摘要 ===")
	displayConfigurationSummary(ctx, manager)

	// 8. 模拟运行状态
	fmt.Println("\n=== VPN服务器运行中 ===")
	fmt.Println("VPN服务器配置完成，模拟运行30秒...")
	fmt.Printf("客户端可以连接到: %s:%d\n", "YOUR_SERVER_IP", vpnConfig.VPNPort)
	fmt.Println("配置详情:")
	fmt.Printf("  VPN网络: %s\n", vpnConfig.VPNNetwork)
	fmt.Printf("  服务器IP: %s\n", vpnConfig.VPNServerIP)
	fmt.Printf("  外部接口: %s\n", vpnConfig.ExternalInterface)

	time.Sleep(30 * time.Second)

	// 9. 清理配置
	fmt.Println("\n=== 清理VPN配置 ===")
	cleanupVPNConfiguration(ctx, manager, vpnConfig)

	fmt.Println("\nWireGuard VPN配置示例完成! ✓")
}

// VPNConfig VPN配置结构
type VPNConfig struct {
	VPNInterface      string   // VPN接口名称
	VPNNetwork        string   // VPN网络范围
	VPNServerIP       string   // VPN服务器IP
	ExternalInterface string   // 外部网络接口
	VPNPort           int      // VPN监听端口
	InternalNetworks  []string // 内网网络范围
}

// setupVPNServerRouting 设置VPN服务器路由
func setupVPNServerRouting(ctx context.Context, manager routing.RouteManager, config VPNConfig) error {
	fmt.Println("配置VPN服务器路由...")

	// 1. 为VPN客户端网络添加路由
	vpnRoute := &routing.RouteConfig{
		Destination: mustParseCIDR(config.VPNNetwork),
		Interface:   config.VPNInterface,
		Table:       routing.DefaultTable,
		Metric:      10,
		Type:        routing.RouteTypeUnicast,
		Protocol:    routing.RouteProtocolStatic,
		Scope:       routing.RouteScopeLink,
		Comment:     "VPN客户端网络路由",
	}

	if err := manager.AddRoute(ctx, vpnRoute); err != nil {
		return fmt.Errorf("添加VPN网络路由失败: %w", err)
	}
	fmt.Printf("  ✓ VPN网络路由已添加: %s -> %s\n",
		config.VPNNetwork, config.VPNInterface)

	// 2. 为内网访问添加路由
	for _, network := range config.InternalNetworks {
		internalRoute := &routing.RouteConfig{
			Destination: mustParseCIDR(network),
			Interface:   config.ExternalInterface,
			Table:       routing.DefaultTable,
			Metric:      20,
			Type:        routing.RouteTypeUnicast,
			Protocol:    routing.RouteProtocolStatic,
			Comment:     fmt.Sprintf("内网访问路由: %s", network),
		}

		if err := manager.AddRoute(ctx, internalRoute); err != nil {
			log.Printf("  添加内网路由失败 %s: %v", network, err)
		} else {
			fmt.Printf("  ✓ 内网路由已添加: %s -> %s\n",
				network, config.ExternalInterface)
		}
	}

	return nil
}

// setupVPNForwarding 设置VPN转发规则
func setupVPNForwarding(fm routing.ForwardManager, config VPNConfig) error {
	fmt.Println("配置VPN转发规则...")

	// 1. 启用IP转发
	if err := fm.EnableIPv4Forward(); err != nil {
		return fmt.Errorf("启用IPv4转发失败: %w", err)
	}
	fmt.Println("  ✓ IPv4转发已启用")

	// 2. 启用VPN接口到外部接口的转发
	if err := fm.EnableForwardBetweenInterfaces(config.VPNInterface, config.ExternalInterface); err != nil {
		log.Printf("  启用VPN到外网转发失败: %v", err)
	} else {
		fmt.Printf("  ✓ %s -> %s 转发已启用\n", config.VPNInterface, config.ExternalInterface)
	}

	// 3. 启用外部接口到VPN接口的转发
	if err := fm.EnableForwardBetweenInterfaces(config.ExternalInterface, config.VPNInterface); err != nil {
		log.Printf("  启用外网到VPN转发失败: %v", err)
	} else {
		fmt.Printf("  ✓ %s -> %s 转发已启用\n", config.ExternalInterface, config.VPNInterface)
	}

	// 4. 为VPN网络启用NAT
	if err := fm.EnableNAT(config.VPNNetwork, config.ExternalInterface); err != nil {
		log.Printf("  为VPN网络启用NAT失败: %v", err)
	} else {
		fmt.Printf("  ✓ VPN网络NAT已启用: %s -> %s\n",
			config.VPNNetwork, config.ExternalInterface)
	}

	// 5. 启用外部接口的masquerade
	if err := fm.EnableMasquerade(config.ExternalInterface); err != nil {
		log.Printf("  启用masquerade失败: %v", err)
	} else {
		fmt.Printf("  ✓ %s masquerade已启用\n", config.ExternalInterface)
	}

	return nil
}

// setupPolicyRouting 设置策略路由
func setupPolicyRouting(ctx context.Context, manager routing.RouteManager, config VPNConfig) error {
	fmt.Println("配置策略路由...")

	// 1. 为VPN流量创建策略路由规则
	vpnRule := &routing.RuleConfig{
		Priority: 100,
		Source:   mustParseCIDR(config.VPNNetwork),
		Table:    routing.DefaultTable,
		Action:   routing.RuleActionToTable,
		Comment:  "VPN客户端流量路由规则",
	}

	if err := manager.AddRule(ctx, vpnRule); err != nil {
		return fmt.Errorf("添加VPN策略路由规则失败: %w", err)
	}
	fmt.Printf("  ✓ VPN策略路由规则已添加: 源 %s -> 表 %d\n",
		config.VPNNetwork, routing.DefaultTable)

	// 2. 为内网访问创建特殊规则
	for i, network := range config.InternalNetworks {
		internalRule := &routing.RuleConfig{
			Priority:    200 + i,
			Source:      mustParseCIDR(config.VPNNetwork),
			Destination: mustParseCIDR(network),
			Table:       routing.DefaultTable,
			Action:      routing.RuleActionToTable,
			Comment:     fmt.Sprintf("VPN访问内网规则: %s", network),
		}

		if err := manager.AddRule(ctx, internalRule); err != nil {
			log.Printf("  添加内网访问规则失败 %s: %v", network, err)
		} else {
			fmt.Printf("  ✓ 内网访问规则已添加: %s -> %s (优先级 %d)\n",
				config.VPNNetwork, network, internalRule.Priority)
		}
	}

	return nil
}

// setupClientRoutes 设置客户端路由示例
func setupClientRoutes(ctx context.Context, manager routing.RouteManager, config VPNConfig) {
	fmt.Println("配置客户端路由示例...")

	// 模拟为特定客户端配置路由
	clientConfigs := []struct {
		clientIP string
		routes   []string
		comment  string
	}{
		{
			clientIP: "10.0.0.2",
			routes:   []string{"192.168.100.0/24"},
			comment:  "客户端1 - 访问特定内网",
		},
		{
			clientIP: "10.0.0.3",
			routes:   []string{"192.168.100.0/24", "192.168.101.0/24"},
			comment:  "客户端2 - 访问多个内网",
		},
	}

	for _, client := range clientConfigs {
		fmt.Printf("  配置客户端 %s:\n", client.clientIP)

		for _, routeNet := range client.routes {
			clientRoute := &routing.RouteConfig{
				Destination: mustParseCIDR(routeNet),
				Gateway:     net.ParseIP(client.clientIP),
				Interface:   config.VPNInterface,
				Table:       routing.DefaultTable,
				Metric:      50,
				Comment:     client.comment,
			}

			if err := manager.AddRoute(ctx, clientRoute); err != nil {
				log.Printf("    添加客户端路由失败 %s: %v", routeNet, err)
			} else {
				fmt.Printf("    ✓ 路由已添加: %s -> %s\n", routeNet, client.clientIP)
			}
		}
	}
}

// displayConfigurationSummary 显示配置摘要
func displayConfigurationSummary(ctx context.Context, manager routing.RouteManager) {
	fmt.Println("当前路由配置:")

	// 显示路由
	routes, err := manager.ListRoutes(ctx, routing.DefaultTable)
	if err != nil {
		log.Printf("  获取路由列表失败: %v", err)
		return
	}

	fmt.Printf("  路由表中有 %d 条路由\n", len(routes))
	vpnRoutes := 0
	for _, route := range routes {
		if route.Comment != "" &&
			(containsString(route.Comment, "VPN") || containsString(route.Comment, "客户端")) {
			vpnRoutes++
		}
	}
	fmt.Printf("  其中VPN相关路由: %d 条\n", vpnRoutes)

	// 显示规则
	rules, err := manager.ListRules(ctx)
	if err != nil {
		log.Printf("  获取规则列表失败: %v", err)
		return
	}

	fmt.Printf("  路由规则数量: %d\n", len(rules))
	vpnRules := 0
	for _, rule := range rules {
		if rule.Comment != "" && containsString(rule.Comment, "VPN") {
			vpnRules++
		}
	}
	fmt.Printf("  其中VPN相关规则: %d 条\n", vpnRules)
}

// cleanupVPNConfiguration 清理VPN配置
func cleanupVPNConfiguration(ctx context.Context, manager routing.RouteManager, config VPNConfig) {
	fmt.Println("清理VPN配置...")

	fm := manager.GetForwardManager()

	// 1. 清理转发规则
	fmt.Println("  清理转发规则...")
	fm.DisableForwardBetweenInterfaces(config.VPNInterface, config.ExternalInterface)
	fm.DisableForwardBetweenInterfaces(config.ExternalInterface, config.VPNInterface)
	fm.DisableNAT(config.VPNNetwork, config.ExternalInterface)
	fm.DisableMasquerade(config.ExternalInterface)

	// 2. 清理路由
	fmt.Println("  清理路由...")
	routes, err := manager.ListRoutes(ctx, routing.DefaultTable)
	if err == nil {
		for _, route := range routes {
			if route.Comment != "" &&
				(containsString(route.Comment, "VPN") || containsString(route.Comment, "客户端")) {
				manager.DeleteRoute(ctx, route.RouteConfig)
			}
		}
	}

	// 3. 清理规则
	fmt.Println("  清理规则...")
	rules, err := manager.ListRules(ctx)
	if err == nil {
		for _, rule := range rules {
			if rule.Comment != "" && containsString(rule.Comment, "VPN") {
				manager.DeleteRule(ctx, rule.RuleConfig)
			}
		}
	}

	fmt.Println("  ✓ VPN配置清理完成")
}

// 辅助函数

// createVPNRouteManager 创建VPN路由管理器
func createVPNRouteManager() (routing.RouteManager, error) {
	options := &routing.ManagerOptions{
		DefaultTable:      routing.DefaultTable,
		MetricsInterval:   30 * time.Second,
		EventBufferSize:   1000,
		EnableIPv4Forward: false, // 手动控制转发
		EnableIPv6Forward: false,
		LogLevel:          "info",
		LogFile:           "",
	}

	return routing.NewRouteManager(options)
}

// mustParseCIDR 解析CIDR，失败时panic
func mustParseCIDR(cidr string) *net.IPNet {
	_, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		panic(fmt.Sprintf("无效的CIDR: %s, 错误: %v", cidr, err))
	}
	return ipNet
}

// containsString 检查字符串是否包含子串
func containsString(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr ||
			(len(s) > len(substr) &&
				(s[:len(substr)] == substr ||
					s[len(s)-len(substr):] == substr ||
					findInString(s, substr))))
}

// findInString 在字符串中查找子串
func findInString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
