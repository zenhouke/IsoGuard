package routing

import (
	"context"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/vishvananda/netlink"
	"github.com/vishvananda/netns"
	"go.uber.org/zap"
	"golang.org/x/sys/unix"
)

// namespaceRouteManager 网络命名空间路由管理器实现
type namespaceRouteManager struct {
	// 命名空间间路由配置存储
	namespaceRoutes   map[string]*NamespaceRouteInfo
	namespaceRoutesMu sync.RWMutex

	// 日志记录
	logger *zap.Logger

	// 当前命名空间句柄缓存
	currentNS netns.NsHandle
	nsMu      sync.RWMutex
}

// NewNamespaceRouteManager 创建新的命名空间路由管理器
func NewNamespaceRouteManager(logger *zap.Logger) (NamespaceRouteManager, error) {
	if logger == nil {
		// 创建默认日志记录器
		var err error
		logger, err = initLogger("info", "")
		if err != nil {
			return nil, fmt.Errorf("failed to create default logger: %w", err)
		}
	}

	// 获取当前命名空间句柄
	currentNS, err := netns.Get()
	if err != nil {
		return nil, fmt.Errorf("failed to get current namespace: %w", err)
	}

	nrm := &namespaceRouteManager{
		namespaceRoutes: make(map[string]*NamespaceRouteInfo),
		logger:          logger,
		currentNS:       currentNS,
	}

	return nrm, nil
}

// AddRouteInNamespace 在指定命名空间中添加路由
func (nrm *namespaceRouteManager) AddRouteInNamespace(ctx context.Context, namespace string, route *RouteConfig) error {
	if namespace == "" {
		return fmt.Errorf("namespace cannot be empty")
	}
	if route == nil {
		return fmt.Errorf("route config cannot be nil")
	}

	nrm.logger.Info("Adding route in namespace",
		zap.String("namespace", namespace),
		zap.String("destination", FormatDestination(route.Destination)),
		zap.String("gateway", route.Gateway.String()))

	return nrm.executeInNamespace(namespace, func() error {
		// 构建netlink路由
		netlinkRoute, err := nrm.buildNetlinkRoute(route)
		if err != nil {
			return fmt.Errorf("failed to build netlink route: %w", err)
		}

		// 添加路由
		if err := netlink.RouteAdd(netlinkRoute); err != nil {
			return fmt.Errorf("failed to add route in namespace %s: %w", namespace, err)
		}

		return nil
	})
}

// DeleteRouteInNamespace 在指定命名空间中删除路由
func (nrm *namespaceRouteManager) DeleteRouteInNamespace(ctx context.Context, namespace string, route *RouteConfig) error {
	if namespace == "" {
		return fmt.Errorf("namespace cannot be empty")
	}
	if route == nil {
		return fmt.Errorf("route config cannot be nil")
	}

	nrm.logger.Info("Deleting route in namespace",
		zap.String("namespace", namespace),
		zap.String("destination", FormatDestination(route.Destination)))

	return nrm.executeInNamespace(namespace, func() error {
		// 构建netlink路由
		netlinkRoute, err := nrm.buildNetlinkRoute(route)
		if err != nil {
			return fmt.Errorf("failed to build netlink route: %w", err)
		}

		// 删除路由
		if err := netlink.RouteDel(netlinkRoute); err != nil {
			return fmt.Errorf("failed to delete route in namespace %s: %w", namespace, err)
		}

		return nil
	})
}

// ListRoutesInNamespace 列出指定命名空间中的路由
func (nrm *namespaceRouteManager) ListRoutesInNamespace(ctx context.Context, namespace string, table int) ([]*RouteInfo, error) {
	if namespace == "" {
		return nil, fmt.Errorf("namespace cannot be empty")
	}

	var routes []*RouteInfo

	err := nrm.executeInNamespace(namespace, func() error {
		// 获取路由列表
		netlinkRoutes, err := netlink.RouteList(nil, unix.AF_UNSPEC)
		if err != nil {
			return fmt.Errorf("failed to list routes: %w", err)
		}

		for _, netlinkRoute := range netlinkRoutes {
			// 过滤指定表（如果指定）
			if table > 0 && netlinkRoute.Table != table {
				continue
			}

			// 跳过本地表的路由
			if netlinkRoute.Table == LocalTable {
				continue
			}

			routeConfig := &RouteConfig{
				Destination: netlinkRoute.Dst,
				Gateway:     netlinkRoute.Gw,
				Table:       netlinkRoute.Table,
				Priority:    netlinkRoute.Priority,
				Type:        NetlinkToRouteType(netlinkRoute.Type),
				Protocol:    RouteProtocol(netlinkRoute.Protocol),
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
			}

			// 获取接口名称
			if netlinkRoute.LinkIndex > 0 {
				link, err := netlink.LinkByIndex(netlinkRoute.LinkIndex)
				if err == nil {
					routeConfig.Interface = link.Attrs().Name
				}
			}

			// 设置源地址
			if netlinkRoute.Src != nil {
				if netlinkRoute.Src.To4() != nil {
					routeConfig.Source = &net.IPNet{IP: netlinkRoute.Src, Mask: net.CIDRMask(32, 32)}
				} else {
					routeConfig.Source = &net.IPNet{IP: netlinkRoute.Src, Mask: net.CIDRMask(128, 128)}
				}
			}

			routeInfo := &RouteInfo{
				RouteConfig: routeConfig,
				State:       RouteStateActive,
				LastUpdated: time.Now(),
			}

			routes = append(routes, routeInfo)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	nrm.logger.Debug("Listed routes in namespace",
		zap.String("namespace", namespace),
		zap.Int("count", len(routes)))

	return routes, nil
}

// SetDefaultRouteInNamespace 在指定命名空间中设置默认路由
func (nrm *namespaceRouteManager) SetDefaultRouteInNamespace(ctx context.Context, namespace, gateway string, table int) error {
	if table <= 0 {
		table = DefaultTable
	}

	gw := net.ParseIP(gateway)
	if gw == nil || gw.To4() == nil {
		return &Error{
			Code:    ErrInvalidGateway,
			Message: "Invalid gateway address",
			Details: gateway,
		}
	}

	route := &RouteConfig{
		Destination: nil, // 默认路由
		Gateway:     gw,
		Table:       table,
		Type:        RouteTypeUnicast,
		Protocol:    RouteProtocolStatic,
		Scope:       RouteScopeUniverse,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	return nrm.AddRouteInNamespace(ctx, namespace, route)
}

// GetDefaultRouteInNamespace 获取指定命名空间中的默认路由
func (nrm *namespaceRouteManager) GetDefaultRouteInNamespace(ctx context.Context, namespace string, table int) (*RouteInfo, error) {
	if table <= 0 {
		table = DefaultTable
	}

	routes, err := nrm.ListRoutesInNamespace(ctx, namespace, table)
	if err != nil {
		return nil, err
	}

	for _, route := range routes {
		if IsDefaultRoute(route.Destination) {
			return route, nil
		}
	}

	return nil, &Error{
		Code:    ErrRouteNotFound,
		Message: "Default route not found",
		Details: fmt.Sprintf("namespace %s, table %d", namespace, table),
	}
}

// AddRuleInNamespace 在指定命名空间中添加路由规则
func (nrm *namespaceRouteManager) AddRuleInNamespace(ctx context.Context, namespace string, rule *RuleConfig) error {
	if namespace == "" {
		return fmt.Errorf("namespace cannot be empty")
	}
	if rule == nil {
		return fmt.Errorf("rule config cannot be nil")
	}

	nrm.logger.Info("Adding rule in namespace",
		zap.String("namespace", namespace),
		zap.Int("priority", rule.Priority),
		zap.Int("table", rule.Table))

	return nrm.executeInNamespace(namespace, func() error {
		// 构建netlink规则
		netlinkRule, err := nrm.buildNetlinkRule(rule)
		if err != nil {
			return fmt.Errorf("failed to build netlink rule: %w", err)
		}

		// 添加规则
		if err := netlink.RuleAdd(netlinkRule); err != nil {
			return fmt.Errorf("failed to add rule in namespace %s: %w", namespace, err)
		}

		return nil
	})
}

// DeleteRuleInNamespace 在指定命名空间中删除路由规则
func (nrm *namespaceRouteManager) DeleteRuleInNamespace(ctx context.Context, namespace string, rule *RuleConfig) error {
	if namespace == "" {
		return fmt.Errorf("namespace cannot be empty")
	}
	if rule == nil {
		return fmt.Errorf("rule config cannot be nil")
	}

	nrm.logger.Info("Deleting rule in namespace",
		zap.String("namespace", namespace),
		zap.Int("priority", rule.Priority))

	return nrm.executeInNamespace(namespace, func() error {
		// 构建netlink规则
		netlinkRule, err := nrm.buildNetlinkRule(rule)
		if err != nil {
			return fmt.Errorf("failed to build netlink rule: %w", err)
		}

		// 删除规则
		if err := netlink.RuleDel(netlinkRule); err != nil {
			return fmt.Errorf("failed to delete rule in namespace %s: %w", namespace, err)
		}

		return nil
	})
}

// ListRulesInNamespace 列出指定命名空间中的路由规则
func (nrm *namespaceRouteManager) ListRulesInNamespace(ctx context.Context, namespace string) ([]*RuleInfo, error) {
	if namespace == "" {
		return nil, fmt.Errorf("namespace cannot be empty")
	}

	var rules []*RuleInfo

	err := nrm.executeInNamespace(namespace, func() error {
		// 获取规则列表
		netlinkRules, err := netlink.RuleList(unix.AF_UNSPEC)
		if err != nil {
			return fmt.Errorf("failed to list rules: %w", err)
		}

		for _, netlinkRule := range netlinkRules {
			ruleConfig := &RuleConfig{
				Priority:     netlinkRule.Priority,
				Source:       netlinkRule.Src,
				Destination:  netlinkRule.Dst,
				InInterface:  netlinkRule.IifName,
				OutInterface: netlinkRule.OifName,
				TOS:          int(netlinkRule.Tos),
				FwMark:       int(netlinkRule.Mark),
				FwMask: func() int {
					if netlinkRule.Mask != nil {
						return int(*netlinkRule.Mask)
					}
					return 0
				}(),
				Table:     netlinkRule.Table,
				Action:    RuleActionToTable, // 默认动作
				Flow:      netlinkRule.Flow,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			ruleInfo := &RuleInfo{
				RuleConfig:  ruleConfig,
				State:       RuleStateActive,
				LastUpdated: time.Now(),
			}

			rules = append(rules, ruleInfo)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	nrm.logger.Debug("Listed rules in namespace",
		zap.String("namespace", namespace),
		zap.Int("count", len(rules)))

	return rules, nil
}

// CreateNamespaceRoute 创建命名空间间路由
func (nrm *namespaceRouteManager) CreateNamespaceRoute(ctx context.Context, fromNS, toNS string, config *NamespaceRouteConfig) error {
	if fromNS == "" || toNS == "" {
		return fmt.Errorf("namespace names cannot be empty")
	}
	if config == nil {
		return fmt.Errorf("namespace route config cannot be nil")
	}

	nrm.namespaceRoutesMu.Lock()
	defer nrm.namespaceRoutesMu.Unlock()

	// 构建命名空间路由键
	routeKey := nrm.buildNamespaceRouteKey(fromNS, toNS, config)

	// 检查是否已存在
	if _, exists := nrm.namespaceRoutes[routeKey]; exists {
		return fmt.Errorf("namespace route already exists: %s", routeKey)
	}

	nrm.logger.Info("Creating namespace route",
		zap.String("from", fromNS),
		zap.String("to", toNS),
		zap.String("source_network", config.SourceNetwork.String()),
		zap.String("target_network", config.TargetNetwork.String()))

	// 1. 创建veth对
	if err := nrm.createVethPair(config.VethPair.Name1, config.VethPair.Name2); err != nil {
		return fmt.Errorf("failed to create veth pair: %w", err)
	}

	// 2. 将veth的一端移动到目标命名空间
	if err := nrm.moveInterfaceToNamespace(config.VethPair.Name2, toNS); err != nil {
		nrm.cleanupVethPair(config.VethPair.Name1, config.VethPair.Name2)
		return fmt.Errorf("failed to move interface to namespace: %w", err)
	}

	// 3. 配置IP地址
	if config.VethPair.IP1 != "" {
		if err := nrm.configureInterfaceInNamespace(fromNS, config.VethPair.Name1, config.VethPair.IP1); err != nil {
			nrm.cleanupNamespaceRoute(fromNS, toNS, config)
			return fmt.Errorf("failed to configure interface in source namespace: %w", err)
		}
	}

	if config.VethPair.IP2 != "" {
		if err := nrm.configureInterfaceInNamespace(toNS, config.VethPair.Name2, config.VethPair.IP2); err != nil {
			nrm.cleanupNamespaceRoute(fromNS, toNS, config)
			return fmt.Errorf("failed to configure interface in target namespace: %w", err)
		}
	}

	// 4. 添加路由规则
	for _, route := range config.Routes {
		if err := nrm.AddRouteInNamespace(ctx, fromNS, &route); err != nil {
			nrm.logger.Error("Failed to add route in source namespace",
				zap.String("namespace", fromNS), zap.Error(err))
			// 继续添加其他路由，不立即失败
		}

		// 创建反向路由到目标命名空间
		reverseRoute := RouteConfig{
			Destination: config.SourceNetwork,
			Interface:   config.VethPair.Name2,
			Table:       route.Table,
			Type:        route.Type,
			Protocol:    route.Protocol,
			Scope:       route.Scope,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		if err := nrm.AddRouteInNamespace(ctx, toNS, &reverseRoute); err != nil {
			nrm.logger.Error("Failed to add reverse route in target namespace",
				zap.String("namespace", toNS), zap.Error(err))
			// 继续添加其他路由，不立即失败
		}
	}

	// 创建命名空间路由信息
	routeInfo := &NamespaceRouteInfo{
		NamespaceRouteConfig: config,
		FromNamespace:        fromNS,
		ToNamespace:          toNS,
		State:                RouteStateActive,
		LastUpdated:          time.Now(),
	}

	// 存储配置
	nrm.namespaceRoutes[routeKey] = routeInfo

	nrm.logger.Info("Namespace route created successfully", zap.String("key", routeKey))
	return nil
}

// DeleteNamespaceRoute 删除命名空间间路由
func (nrm *namespaceRouteManager) DeleteNamespaceRoute(ctx context.Context, fromNS, toNS string, config *NamespaceRouteConfig) error {
	if fromNS == "" || toNS == "" {
		return fmt.Errorf("namespace names cannot be empty")
	}
	if config == nil {
		return fmt.Errorf("namespace route config cannot be nil")
	}

	nrm.namespaceRoutesMu.Lock()
	defer nrm.namespaceRoutesMu.Unlock()

	// 构建命名空间路由键
	routeKey := nrm.buildNamespaceRouteKey(fromNS, toNS, config)

	// 检查是否存在
	if _, exists := nrm.namespaceRoutes[routeKey]; !exists {
		return fmt.Errorf("namespace route not found: %s", routeKey)
	}

	nrm.logger.Info("Deleting namespace route", zap.String("key", routeKey))

	// 清理命名空间路由
	nrm.cleanupNamespaceRoute(fromNS, toNS, config)

	// 从存储中删除
	delete(nrm.namespaceRoutes, routeKey)

	nrm.logger.Info("Namespace route deleted successfully", zap.String("key", routeKey))
	return nil
}

// ListNamespaceRoutes 列出所有命名空间间路由
func (nrm *namespaceRouteManager) ListNamespaceRoutes(ctx context.Context) ([]*NamespaceRouteInfo, error) {
	nrm.namespaceRoutesMu.RLock()
	defer nrm.namespaceRoutesMu.RUnlock()

	routes := make([]*NamespaceRouteInfo, 0, len(nrm.namespaceRoutes))
	for _, route := range nrm.namespaceRoutes {
		routes = append(routes, route)
	}

	return routes, nil
}

// 内部方法

// executeInNamespace 在指定命名空间中执行函数
func (nrm *namespaceRouteManager) executeInNamespace(namespace string, fn func() error) error {
	// 如果是当前命名空间或空字符串，直接执行
	if namespace == "" {
		return fn()
	}

	// 获取目标命名空间句柄
	targetNS, err := netns.GetFromName(namespace)
	if err != nil {
		return fmt.Errorf("failed to get namespace %s: %w", namespace, err)
	}
	defer targetNS.Close()

	// 获取当前命名空间句柄
	currentNS, err := netns.Get()
	if err != nil {
		return fmt.Errorf("failed to get current namespace: %w", err)
	}
	defer currentNS.Close()

	// 切换到目标命名空间
	if err := netns.Set(targetNS); err != nil {
		return fmt.Errorf("failed to set namespace %s: %w", namespace, err)
	}

	// 执行函数
	execErr := fn()

	// 切换回原命名空间
	if err := netns.Set(currentNS); err != nil {
		nrm.logger.Error("Failed to restore original namespace", zap.Error(err))
		// 这是严重错误，但我们仍然返回原始的执行错误
	}

	return execErr
}

// buildNetlinkRoute 构建netlink路由对象
func (nrm *namespaceRouteManager) buildNetlinkRoute(route *RouteConfig) (*netlink.Route, error) {
	netlinkRoute := &netlink.Route{
		Dst:      route.Destination,
		Gw:       route.Gateway,
		Table:    route.Table,
		Priority: route.Priority,
		Type:     RouteTypeToNetlink(route.Type),
	}

	// 设置接口
	if route.Interface != "" {
		link, err := netlink.LinkByName(route.Interface)
		if err != nil {
			return nil, fmt.Errorf("failed to find interface %s: %w", route.Interface, err)
		}
		netlinkRoute.LinkIndex = link.Attrs().Index
	}

	// 设置源地址
	if route.Source != nil {
		netlinkRoute.Src = route.Source.IP
	}

	return netlinkRoute, nil
}

// buildNetlinkRule 构建netlink规则对象
func (nrm *namespaceRouteManager) buildNetlinkRule(rule *RuleConfig) (*netlink.Rule, error) {
	netlinkRule := netlink.NewRule()

	netlinkRule.Priority = rule.Priority
	netlinkRule.Table = rule.Table
	netlinkRule.Src = rule.Source
	netlinkRule.Dst = rule.Destination

	// 设置输入接口
	if rule.InInterface != "" {
		netlinkRule.IifName = rule.InInterface
	}

	// 设置输出接口
	if rule.OutInterface != "" {
		netlinkRule.OifName = rule.OutInterface
	}

	// 设置TOS
	if rule.TOS > 0 {
		netlinkRule.Tos = uint(rule.TOS)
	}

	// 设置fwmark
	if rule.FwMark > 0 {
		netlinkRule.Mark = uint32(rule.FwMark)
		if rule.FwMask > 0 {
			mask := uint32(rule.FwMask)
			netlinkRule.Mask = &mask
		}
	}

	// 设置流量类型
	if rule.Flow > 0 {
		netlinkRule.Flow = rule.Flow
	}

	return netlinkRule, nil
}

// createVethPair 创建veth对
func (nrm *namespaceRouteManager) createVethPair(name1, name2 string) error {
	// 创建veth对
	veth1 := &netlink.Veth{
		LinkAttrs: netlink.LinkAttrs{Name: name1},
		PeerName:  name2,
	}

	if err := netlink.LinkAdd(veth1); err != nil {
		return fmt.Errorf("failed to create veth pair: %w", err)
	}

	nrm.logger.Debug("Veth pair created",
		zap.String("name1", name1),
		zap.String("name2", name2))

	return nil
}

// moveInterfaceToNamespace 将接口移动到指定命名空间
func (nrm *namespaceRouteManager) moveInterfaceToNamespace(interfaceName, namespace string) error {
	// 获取接口
	link, err := netlink.LinkByName(interfaceName)
	if err != nil {
		return fmt.Errorf("failed to find interface %s: %w", interfaceName, err)
	}

	// 获取目标命名空间
	targetNS, err := netns.GetFromName(namespace)
	if err != nil {
		return fmt.Errorf("failed to get namespace %s: %w", namespace, err)
	}
	defer targetNS.Close()

	// 移动接口到命名空间
	if err := netlink.LinkSetNsFd(link, int(targetNS)); err != nil {
		return fmt.Errorf("failed to move interface %s to namespace %s: %w", interfaceName, namespace, err)
	}

	nrm.logger.Debug("Interface moved to namespace",
		zap.String("interface", interfaceName),
		zap.String("namespace", namespace))

	return nil
}

// configureInterfaceInNamespace 在指定命名空间中配置接口
func (nrm *namespaceRouteManager) configureInterfaceInNamespace(namespace, interfaceName, ipAddr string) error {
	return nrm.executeInNamespace(namespace, func() error {
		// 获取接口
		link, err := netlink.LinkByName(interfaceName)
		if err != nil {
			return fmt.Errorf("failed to find interface %s: %w", interfaceName, err)
		}

		// 启动接口
		if err := netlink.LinkSetUp(link); err != nil {
			return fmt.Errorf("failed to bring up interface %s: %w", interfaceName, err)
		}

		// 解析IP地址
		ip, ipNet, err := net.ParseCIDR(ipAddr)
		if err != nil {
			return fmt.Errorf("failed to parse IP address %s: %w", ipAddr, err)
		}
		ipNet.IP = ip

		// 添加IP地址
		addr := &netlink.Addr{IPNet: ipNet}
		if err := netlink.AddrAdd(link, addr); err != nil {
			return fmt.Errorf("failed to add IP address %s to interface %s: %w", ipAddr, interfaceName, err)
		}

		nrm.logger.Debug("Interface configured in namespace",
			zap.String("namespace", namespace),
			zap.String("interface", interfaceName),
			zap.String("ip", ipAddr))

		return nil
	})
}

// buildNamespaceRouteKey 构建命名空间路由键
func (nrm *namespaceRouteManager) buildNamespaceRouteKey(fromNS, toNS string, config *NamespaceRouteConfig) string {
	return fmt.Sprintf("%s->%s:%s->%s",
		fromNS, toNS,
		config.SourceNetwork.String(),
		config.TargetNetwork.String())
}

// cleanupNamespaceRoute 清理命名空间路由
func (nrm *namespaceRouteManager) cleanupNamespaceRoute(fromNS, toNS string, config *NamespaceRouteConfig) {
	// 删除路由规则
	for _, route := range config.Routes {
		if err := nrm.DeleteRouteInNamespace(context.Background(), fromNS, &route); err != nil {
			nrm.logger.Warn("Failed to delete route in source namespace",
				zap.String("namespace", fromNS), zap.Error(err))
		}

		reverseRoute := RouteConfig{
			Destination: config.SourceNetwork,
			Interface:   config.VethPair.Name2,
			Table:       route.Table,
		}

		if err := nrm.DeleteRouteInNamespace(context.Background(), toNS, &reverseRoute); err != nil {
			nrm.logger.Warn("Failed to delete reverse route in target namespace",
				zap.String("namespace", toNS), zap.Error(err))
		}
	}

	// 清理veth对
	nrm.cleanupVethPair(config.VethPair.Name1, config.VethPair.Name2)
}

// cleanupVethPair 清理veth对
func (nrm *namespaceRouteManager) cleanupVethPair(name1, name2 string) {
	// 删除veth接口（只需要删除一个，另一个会自动删除）
	if link, err := netlink.LinkByName(name1); err == nil {
		if err := netlink.LinkDel(link); err != nil {
			nrm.logger.Warn("Failed to delete veth interface",
				zap.String("interface", name1), zap.Error(err))
		}
	}

	// 尝试在不同命名空间中删除另一个接口
	// 这通常不需要，因为删除veth的一端会自动删除另一端
	// 但为了确保清理完整，我们仍然尝试

	nrm.logger.Debug("Veth pair cleanup completed",
		zap.String("name1", name1),
		zap.String("name2", name2))
}
