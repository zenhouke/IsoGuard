package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	"wg-manager/pkg/routing"
)

// NamespaceRoutingExample 命名空间路由示例
func main() {
	fmt.Println("=== 网络命名空间路由管理示例 ===")
	fmt.Println("此示例演示如何在网络命名空间中管理路由")
	fmt.Println("注意: 此示例需要root权限才能正常运行")

	// 创建上下文
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	// 1. 创建路由管理器
	manager, err := createNamespaceRouteManager()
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

	// 3. 获取命名空间路由管理器
	nsManager := manager.GetNamespaceManager()
	if nsManager == nil {
		log.Fatalf("无法获取命名空间路由管理器")
	}

	// 定义测试命名空间
	testNamespaces := []string{"test-ns-1", "test-ns-2", "test-ns-vpn"}

	// 4. 在命名空间中管理路由
	fmt.Println("\n=== 命名空间路由管理 ===")
	demonstrateNamespaceRouting(ctx, nsManager, testNamespaces)

	// 5. 命名空间间路由配置
	fmt.Println("\n=== 命名空间间路由配置 ===")
	demonstrateInterNamespaceRouting(ctx, nsManager, testNamespaces)

	// 6. 命名空间规则管理
	fmt.Println("\n=== 命名空间规则管理 ===")
	demonstrateNamespaceRules(ctx, nsManager, testNamespaces)

	// 7. 复杂网络拓扑示例
	fmt.Println("\n=== 复杂网络拓扑示例 ===")
	demonstrateComplexTopology(ctx, manager, testNamespaces)

	// 8. 显示配置摘要
	fmt.Println("\n=== 配置摘要 ===")
	displayNamespaceConfigSummary(ctx, nsManager)

	fmt.Println("\n网络命名空间路由示例完成! ✓")
}

// demonstrateNamespaceRouting 演示命名空间路由管理
func demonstrateNamespaceRouting(ctx context.Context, nsManager routing.NamespaceRouteManager, namespaces []string) {
	fmt.Println("在命名空间中配置路由...")

	for i, ns := range namespaces {
		fmt.Printf("\n配置命名空间: %s\n", ns)

		// 为每个命名空间配置不同的路由
		routes := []*routing.RouteConfig{
			{
				Destination: mustParseCIDR(fmt.Sprintf("10.%d.0.0/24", 10+i)),
				Gateway:     net.ParseIP(fmt.Sprintf("10.%d.1.1", 10+i)),
				Interface:   "eth0",
				Table:       routing.DefaultTable,
				Metric:      100 + i*10,
				Type:        routing.RouteTypeUnicast,
				Protocol:    routing.RouteProtocolStatic,
				Comment:     fmt.Sprintf("命名空间 %s 专用路由", ns),
			},
			{
				Destination: mustParseCIDR(fmt.Sprintf("172.16.%d.0/24", i)),
				Interface:   "lo",
				Table:       routing.DefaultTable,
				Metric:      200 + i*10,
				Type:        routing.RouteTypeLocal,
				Protocol:    routing.RouteProtocolKernel,
				Comment:     fmt.Sprintf("命名空间 %s 本地路由", ns),
			},
		}

		for j, route := range routes {
			fmt.Printf("  添加路由 %d: %s", j+1, route.Destination.String())
			if route.Gateway != nil {
				fmt.Printf(" -> %s", route.Gateway.String())
			}
			fmt.Printf(" (via %s)\n", route.Interface)

			if err := nsManager.AddRouteInNamespace(ctx, ns, route); err != nil {
				log.Printf("    添加命名空间路由失败: %v", err)
			} else {
				fmt.Printf("    ✓ 路由添加成功\n")
			}
		}

		// 在命名空间中设置默认路由
		defaultGW := fmt.Sprintf("10.%d.1.1", 10+i)
		fmt.Printf("  设置默认路由: %s\n", defaultGW)
		if err := nsManager.SetDefaultRouteInNamespace(ctx, ns, defaultGW, routing.DefaultTable); err != nil {
			log.Printf("    设置默认路由失败: %v", err)
		} else {
			fmt.Printf("    ✓ 默认路由设置成功\n")
		}

		// 查询命名空间中的路由
		fmt.Printf("  查询命名空间路由...\n")
		nsRoutes, err := nsManager.ListRoutesInNamespace(ctx, ns, routing.DefaultTable)
		if err != nil {
			log.Printf("    查询命名空间路由失败: %v", err)
		} else {
			fmt.Printf("    找到 %d 条路由\n", len(nsRoutes))
		}
	}
}

// demonstrateInterNamespaceRouting 演示命名空间间路由
func demonstrateInterNamespaceRouting(ctx context.Context, nsManager routing.NamespaceRouteManager, namespaces []string) {
	fmt.Println("配置命名空间间路由...")

	if len(namespaces) < 2 {
		fmt.Println("  需要至少2个命名空间来演示间路由")
		return
	}

	// 配置第一对命名空间间的路由
	fromNS := namespaces[0]
	toNS := namespaces[1]

	fmt.Printf("配置 %s <-> %s 间的路由\n", fromNS, toNS)

	// 创建命名空间间路由配置
	nsRouteConfig := &routing.NamespaceRouteConfig{
		SourceNetwork: mustParseCIDR("10.10.0.0/24"),
		TargetNetwork: mustParseCIDR("10.11.0.0/24"),
		VethPair: routing.VethPairConfig{
			Name1: "veth-" + fromNS,
			Name2: "veth-" + toNS,
			IP1:   "10.100.1.1/30",
			IP2:   "10.100.1.2/30",
		},
		Routes: []routing.RouteConfig{
			{
				Destination: mustParseCIDR("10.11.0.0/24"),
				Gateway:     net.ParseIP("10.100.1.2"),
				Interface:   "veth-" + fromNS,
				Table:       routing.DefaultTable,
				Metric:      50,
				Comment:     fmt.Sprintf("从 %s 到 %s 的路由", fromNS, toNS),
			},
		},
		Comment: fmt.Sprintf("命名空间 %s 到 %s 的连接", fromNS, toNS),
	}

	fmt.Printf("  创建Veth对: %s <-> %s\n",
		nsRouteConfig.VethPair.Name1, nsRouteConfig.VethPair.Name2)
	fmt.Printf("  IP配置: %s <-> %s\n",
		nsRouteConfig.VethPair.IP1, nsRouteConfig.VethPair.IP2)

	if err := nsManager.CreateNamespaceRoute(ctx, fromNS, toNS, nsRouteConfig); err != nil {
		log.Printf("  创建命名空间间路由失败: %v", err)
	} else {
		fmt.Printf("  ✓ 命名空间间路由创建成功\n")
	}

	// 配置VPN命名空间的路由
	if len(namespaces) >= 3 {
		vpnNS := namespaces[2]
		fmt.Printf("\n配置VPN命名空间: %s\n", vpnNS)

		vpnRouteConfig := &routing.NamespaceRouteConfig{
			SourceNetwork: mustParseCIDR("10.0.0.0/24"),    // VPN客户端网络
			TargetNetwork: mustParseCIDR("192.168.0.0/16"), // 企业内网
			VethPair: routing.VethPairConfig{
				Name1: "veth-vpn-gw",
				Name2: "veth-vpn-int",
				IP1:   "10.200.1.1/30",
				IP2:   "10.200.1.2/30",
			},
			Routes: []routing.RouteConfig{
				{
					Destination: mustParseCIDR("192.168.0.0/16"),
					Gateway:     net.ParseIP("10.200.1.2"),
					Interface:   "veth-vpn-gw",
					Table:       routing.DefaultTable,
					Comment:     "VPN到内网的路由",
				},
				{
					Destination: mustParseCIDR("10.0.0.0/24"),
					Gateway:     net.ParseIP("10.200.1.1"),
					Interface:   "veth-vpn-int",
					Table:       routing.DefaultTable,
					Comment:     "内网到VPN的路由",
				},
			},
			Comment: "VPN网关命名空间路由配置",
		}

		if err := nsManager.CreateNamespaceRoute(ctx, "default", vpnNS, vpnRouteConfig); err != nil {
			log.Printf("  配置VPN命名空间路由失败: %v", err)
		} else {
			fmt.Printf("  ✓ VPN命名空间路由配置成功\n")
		}
	}

	// 列出所有命名空间间路由
	fmt.Println("\n查询所有命名空间间路由:")
	allNSRoutes, err := nsManager.ListNamespaceRoutes(ctx)
	if err != nil {
		log.Printf("  查询失败: %v", err)
	} else {
		fmt.Printf("  找到 %d 个命名空间间路由配置\n", len(allNSRoutes))
		for i, nsRoute := range allNSRoutes {
			fmt.Printf("    %d. %s -> %s (%s)\n",
				i+1, nsRoute.FromNamespace, nsRoute.ToNamespace, nsRoute.Comment)
		}
	}
}

// demonstrateNamespaceRules 演示命名空间规则管理
func demonstrateNamespaceRules(ctx context.Context, nsManager routing.NamespaceRouteManager, namespaces []string) {
	fmt.Println("配置命名空间路由规则...")

	for i, ns := range namespaces {
		fmt.Printf("\n配置命名空间 %s 的路由规则:\n", ns)

		// 为每个命名空间配置策略路由规则
		rules := []*routing.RuleConfig{
			{
				Priority: 1000 + i*100,
				Source:   mustParseCIDR(fmt.Sprintf("10.%d.0.0/24", 10+i)),
				Table:    routing.DefaultTable,
				Action:   routing.RuleActionToTable,
				TOS:      0,
				FwMark:   int(100 + i),
				FwMask:   0xffff,
				Comment:  fmt.Sprintf("命名空间 %s 源地址路由规则", ns),
			},
			{
				Priority:    2000 + i*100,
				Destination: mustParseCIDR(fmt.Sprintf("172.16.%d.0/24", i)),
				Table:       routing.DefaultTable,
				Action:      routing.RuleActionToTable,
				Comment:     fmt.Sprintf("命名空间 %s 目标地址路由规则", ns),
			},
		}

		for j, rule := range rules {
			fmt.Printf("  添加规则 %d (优先级 %d):\n", j+1, rule.Priority)
			if rule.Source != nil {
				fmt.Printf("    源: %s\n", rule.Source.String())
			}
			if rule.Destination != nil {
				fmt.Printf("    目标: %s\n", rule.Destination.String())
			}
			fmt.Printf("    动作: %v -> 表 %d\n", rule.Action, rule.Table)

			if err := nsManager.AddRuleInNamespace(ctx, ns, rule); err != nil {
				log.Printf("    添加规则失败: %v", err)
			} else {
				fmt.Printf("    ✓ 规则添加成功\n")
			}
		}

		// 查询命名空间中的规则
		fmt.Printf("  查询命名空间规则...\n")
		nsRules, err := nsManager.ListRulesInNamespace(ctx, ns)
		if err != nil {
			log.Printf("    查询规则失败: %v", err)
		} else {
			fmt.Printf("    找到 %d 条规则\n", len(nsRules))
		}
	}
}

// demonstrateComplexTopology 演示复杂网络拓扑
func demonstrateComplexTopology(ctx context.Context, manager routing.RouteManager, namespaces []string) {
	fmt.Println("配置复杂网络拓扑...")

	// 场景: 多租户网络隔离
	// - 每个命名空间代表一个租户
	// - 租户间通过网关进行受控访问
	// - VPN命名空间提供外部访问

	fmt.Println("  配置多租户网络隔离拓扑:")
	fmt.Println("    - 租户1: 开发环境 (10.10.0.0/24)")
	fmt.Println("    - 租户2: 测试环境 (10.11.0.0/24)")
	fmt.Println("    - VPN网关: 外部访问 (10.0.0.0/24)")
	fmt.Println("    - 管理网络: 运维访问 (192.168.100.0/24)")

	// 为主路由表添加汇总路由
	summaryRoutes := []*routing.RouteConfig{
		{
			Destination: mustParseCIDR("10.10.0.0/16"), // 汇总所有租户网络
			Interface:   "br-tenant",                   // 假设的桥接接口
			Table:       routing.DefaultTable,
			Metric:      10,
			Type:        routing.RouteTypeUnicast,
			Protocol:    routing.RouteProtocolStatic,
			Comment:     "多租户网络汇总路由",
		},
		{
			Destination: mustParseCIDR("192.168.100.0/24"), // 管理网络
			Interface:   "br-mgmt",
			Table:       routing.DefaultTable,
			Metric:      5,
			Type:        routing.RouteTypeUnicast,
			Protocol:    routing.RouteProtocolStatic,
			Comment:     "管理网络路由",
		},
	}

	for _, route := range summaryRoutes {
		fmt.Printf("  添加汇总路由: %s -> %s\n",
			route.Destination.String(), route.Interface)

		if err := manager.AddRoute(ctx, route); err != nil {
			log.Printf("    添加汇总路由失败: %v", err)
		} else {
			fmt.Printf("    ✓ 汇总路由添加成功\n")
		}
	}

	// 配置跨租户访问控制规则
	fmt.Println("  配置访问控制规则:")

	accessRules := []*routing.RuleConfig{
		{
			Priority: 50,
			Source:   mustParseCIDR("192.168.100.0/24"), // 管理网络可访问所有租户
			Table:    routing.DefaultTable,
			Action:   routing.RuleActionToTable,
			Comment:  "管理网络全访问规则",
		},
		{
			Priority:    100,
			Source:      mustParseCIDR("10.10.0.0/24"), // 开发环境
			Destination: mustParseCIDR("10.11.0.0/24"), // 不能直接访问测试环境
			Action:      routing.RuleActionProhibit,
			Comment:     "开发环境隔离规则",
		},
		{
			Priority:    101,
			Source:      mustParseCIDR("10.11.0.0/24"), // 测试环境
			Destination: mustParseCIDR("10.10.0.0/24"), // 不能直接访问开发环境
			Action:      routing.RuleActionProhibit,
			Comment:     "测试环境隔离规则",
		},
	}

	for _, rule := range accessRules {
		fmt.Printf("  添加访问控制规则 (优先级 %d): ", rule.Priority)
		if rule.Source != nil {
			fmt.Printf("%s ", rule.Source.String())
		}
		if rule.Destination != nil {
			fmt.Printf("-> %s ", rule.Destination.String())
		}
		fmt.Printf("(%v)\n", rule.Action)

		if err := manager.AddRule(ctx, rule); err != nil {
			log.Printf("    添加访问控制规则失败: %v", err)
		} else {
			fmt.Printf("    ✓ 访问控制规则添加成功\n")
		}
	}
}

// displayNamespaceConfigSummary 显示命名空间配置摘要
func displayNamespaceConfigSummary(ctx context.Context, nsManager routing.NamespaceRouteManager) {
	fmt.Println("命名空间配置摘要:")

	// 显示命名空间间路由
	nsRoutes, err := nsManager.ListNamespaceRoutes(ctx)
	if err != nil {
		log.Printf("  获取命名空间间路由失败: %v", err)
	} else {
		fmt.Printf("  命名空间间路由: %d 个\n", len(nsRoutes))
		for _, nsRoute := range nsRoutes {
			fmt.Printf("    %s <-> %s: %s\n",
				nsRoute.FromNamespace, nsRoute.ToNamespace, nsRoute.Comment)
		}
	}

	fmt.Println("  各命名空间配置:")
	testNamespaces := []string{"test-ns-1", "test-ns-2", "test-ns-vpn"}

	for _, ns := range testNamespaces {
		fmt.Printf("    命名空间 %s:\n", ns)

		// 查询路由
		routes, err := nsManager.ListRoutesInNamespace(ctx, ns, routing.DefaultTable)
		if err != nil {
			fmt.Printf("      路由: 查询失败 (%v)\n", err)
		} else {
			fmt.Printf("      路由: %d 条\n", len(routes))
		}

		// 查询规则
		rules, err := nsManager.ListRulesInNamespace(ctx, ns)
		if err != nil {
			fmt.Printf("      规则: 查询失败 (%v)\n", err)
		} else {
			fmt.Printf("      规则: %d 条\n", len(rules))
		}
	}
}

// 辅助函数

// createNamespaceRouteManager 创建命名空间路由管理器
func createNamespaceRouteManager() (routing.RouteManager, error) {
	options := &routing.ManagerOptions{
		DefaultTable:      routing.DefaultTable,
		MetricsInterval:   60 * time.Second,
		EventBufferSize:   1000,
		EnableIPv4Forward: false,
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
