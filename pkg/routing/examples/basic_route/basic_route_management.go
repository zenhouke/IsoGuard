package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	"wg-manager/pkg/routing"
)

// BasicRouteManagementExample 基本路由管理示例
func main() {
	fmt.Println("=== 基本路由管理示例 ===")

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

	// 3. 添加静态路由
	fmt.Println("\n=== 添加路由 ===")
	routes := []*routing.RouteConfig{
		{
			Destination: mustParseCIDR("192.168.10.0/24"),
			Gateway:     net.ParseIP("192.168.1.1"),
			Interface:   "eth0",
			Table:       routing.DefaultTable,
			Metric:      100,
			Type:        routing.RouteTypeUnicast,
			Protocol:    routing.RouteProtocolStatic,
			Scope:       routing.RouteScopeUniverse,
			Comment:     "测试路由 - 内网访问",
		},
		{
			Destination: mustParseCIDR("10.0.0.0/8"),
			Gateway:     net.ParseIP("192.168.1.2"),
			Interface:   "eth0",
			Table:       routing.DefaultTable,
			Metric:      200,
			Type:        routing.RouteTypeUnicast,
			Protocol:    routing.RouteProtocolStatic,
			Comment:     "测试路由 - 10网段",
		},
	}

	for i, route := range routes {
		fmt.Printf("添加路由 %d: %s -> %s\n", i+1,
			route.Destination.String(), route.Gateway.String())

		if err := manager.AddRoute(ctx, route); err != nil {
			log.Printf("添加路由失败: %v", err)
		} else {
			fmt.Printf("  ✓ 路由添加成功\n")
		}
	}

	// 4. 查询路由
	fmt.Println("\n=== 查询路由 ===")

	// 查询特定路由
	fmt.Println("查询特定路由:")
	routeInfo, err := manager.GetRoute(ctx, "192.168.10.0/24")
	if err != nil {
		log.Printf("查询路由失败: %v", err)
	} else if routeInfo != nil {
		printRouteInfo(routeInfo)
	}

	// 列出所有路由
	fmt.Println("\n查询路由表中的所有路由:")
	allRoutes, err := manager.ListRoutes(ctx, routing.DefaultTable)
	if err != nil {
		log.Printf("列出路由失败: %v", err)
	} else {
		fmt.Printf("找到 %d 条路由:\n", len(allRoutes))
		for i, route := range allRoutes {
			if i < 5 { // 只显示前5条
				fmt.Printf("  %d. %s -> %s (metric: %d)\n",
					i+1, route.Destination.String(), route.Gateway.String(), route.Metric)
			}
		}
		if len(allRoutes) > 5 {
			fmt.Printf("  ... 还有 %d 条路由\n", len(allRoutes)-5)
		}
	}

	// 5. 设置默认路由
	fmt.Println("\n=== 默认路由管理 ===")
	fmt.Println("设置默认路由...")
	if err := manager.SetDefaultRoute(ctx, "192.168.1.1", routing.DefaultTable); err != nil {
		log.Printf("设置默认路由失败: %v", err)
	} else {
		fmt.Println("  ✓ 默认路由设置成功")
	}

	// 查询默认路由
	defaultRoute, err := manager.GetDefaultRoute(ctx, routing.DefaultTable)
	if err != nil {
		log.Printf("查询默认路由失败: %v", err)
	} else if defaultRoute != nil {
		fmt.Printf("当前默认路由: %s\n", defaultRoute.Gateway.String())
	}

	// 6. 路由规则管理
	fmt.Println("\n=== 路由规则管理 ===")

	rule := &routing.RuleConfig{
		Priority:    1000,
		Source:      mustParseCIDR("192.168.1.0/24"),
		Destination: mustParseCIDR("10.0.0.0/8"),
		Table:       routing.DefaultTable,
		Action:      routing.RuleActionToTable,
		TOS:         0,
		FwMark:      0,
		FwMask:      0,
		Comment:     "测试规则 - 内网流量路由",
	}

	fmt.Printf("添加路由规则: %s -> %s (优先级: %d)\n",
		rule.Source.String(), rule.Destination.String(), rule.Priority)

	if err := manager.AddRule(ctx, rule); err != nil {
		log.Printf("添加规则失败: %v", err)
	} else {
		fmt.Println("  ✓ 规则添加成功")
	}

	// 列出规则
	rules, err := manager.ListRules(ctx)
	if err != nil {
		log.Printf("列出规则失败: %v", err)
	} else {
		fmt.Printf("当前系统规则数量: %d\n", len(rules))
		fmt.Println("最近添加的规则:")
		for i, r := range rules {
			if i < 3 && r.Priority >= 1000 { // 显示用户添加的规则
				fmt.Printf("  优先级 %d: %s -> %s (动作: %v)\n",
					r.Priority, formatNetOrEmpty(r.Source),
					formatNetOrEmpty(r.Destination), r.Action)
			}
		}
	}

	// 7. 清理资源
	fmt.Println("\n=== 清理资源 ===")

	// 删除添加的路由
	fmt.Println("删除测试路由...")
	for _, route := range routes {
		if err := manager.DeleteRoute(ctx, route); err != nil {
			log.Printf("删除路由失败: %v", err)
		}
	}

	// 删除规则
	fmt.Println("删除测试规则...")
	if err := manager.DeleteRule(ctx, rule); err != nil {
		log.Printf("删除规则失败: %v", err)
	}

	// 删除默认路由
	fmt.Println("删除默认路由...")
	if err := manager.DeleteDefaultRoute(ctx, routing.DefaultTable); err != nil {
		log.Printf("删除默认路由失败: %v", err)
	}

	fmt.Println("\n示例完成! ✓")
}

// createRouteManager 创建路由管理器
func createRouteManager() (routing.RouteManager, error) {
	options := &routing.ManagerOptions{
		DefaultTable:      routing.DefaultTable,
		MetricsInterval:   60 * time.Second,
		EventBufferSize:   1000,
		EnableIPv4Forward: false, // 示例中不自动启用转发
		EnableIPv6Forward: false,
		LogLevel:          "info",
		LogFile:           "", // 输出到标准输出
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

// printRouteInfo 打印路由信息
func printRouteInfo(route *routing.RouteInfo) {
	fmt.Printf("路由详情:\n")
	fmt.Printf("  目标: %s\n", route.Destination.String())
	fmt.Printf("  网关: %s\n", route.Gateway.String())
	fmt.Printf("  接口: %s\n", route.Interface)
	fmt.Printf("  表ID: %d\n", route.Table)
	fmt.Printf("  度量: %d\n", route.Metric)
	fmt.Printf("  类型: %v\n", route.Type)
	fmt.Printf("  协议: %v\n", route.Protocol)
	fmt.Printf("  状态: %v\n", route.State)
	if route.Comment != "" {
		fmt.Printf("  备注: %s\n", route.Comment)
	}
}

// formatNetOrEmpty 格式化网络地址，空时返回"any"
func formatNetOrEmpty(net *net.IPNet) string {
	if net == nil {
		return "any"
	}
	return net.String()
}
