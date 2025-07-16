package routing

import (
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/vishvananda/netlink"
	"go.uber.org/zap"
)

// routeManager 路由管理器实现
type routeManager struct {
	// 子管理器
	forwardManager   ForwardManager
	namespaceManager NamespaceRouteManager

	// 路由和规则缓存
	routes   map[string]*RouteInfo // key: destination-gateway-table
	rules    map[string]*RuleInfo  // key: priority-action-table
	routesMu sync.RWMutex
	rulesMu  sync.RWMutex

	// 配置选项
	options *ManagerOptions

	// 事件和监控
	eventChan chan *Event
	stopChan  chan struct{}

	// 日志记录
	logger *zap.Logger

	// 状态管理
	running   bool
	runningMu sync.RWMutex
}

// NewRouteManager 创建新的路由管理器
func NewRouteManager(options *ManagerOptions) (RouteManager, error) {
	if options == nil {
		options = &ManagerOptions{
			DefaultTable:      DefaultTable,
			MetricsInterval:   DefaultMetricsInterval,
			EventBufferSize:   DefaultEventBufferSize,
			EnableIPv4Forward: false,
			EnableIPv6Forward: false,
		}
	}

	// 确保关键配置项有合理的默认值
	if options.DefaultTable <= 0 {
		options.DefaultTable = DefaultTable
	}
	if options.MetricsInterval <= 0 {
		options.MetricsInterval = DefaultMetricsInterval
	}
	if options.EventBufferSize <= 0 {
		options.EventBufferSize = DefaultEventBufferSize
	}

	// 初始化日志记录器
	logger, err := initLogger(options.LogLevel, options.LogFile)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize logger: %w", err)
	}

	// 创建转发管理器
	forwardManager, err := NewForwardManager(logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create forward manager: %w", err)
	}

	// 创建命名空间路由管理器
	namespaceManager, err := NewNamespaceRouteManager(logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create namespace route manager: %w", err)
	}

	// 创建事件通道
	eventChan := make(chan *Event, options.EventBufferSize)

	rm := &routeManager{
		forwardManager:   forwardManager,
		namespaceManager: namespaceManager,
		routes:           make(map[string]*RouteInfo),
		rules:            make(map[string]*RuleInfo),
		options:          options,
		eventChan:        eventChan,
		stopChan:         make(chan struct{}),
		logger:           logger,
	}

	return rm, nil
}

// Start 启动路由管理器
func (rm *routeManager) Start(ctx context.Context) error {
	rm.runningMu.Lock()
	defer rm.runningMu.Unlock()

	if rm.running {
		return fmt.Errorf("route manager is already running")
	}

	rm.logger.Info("Starting route manager")

	// 配置IP转发
	if rm.options.EnableIPv4Forward {
		if err := rm.forwardManager.EnableIPv4Forward(); err != nil {
			rm.logger.Error("Failed to enable IPv4 forwarding", zap.Error(err))
			return fmt.Errorf("failed to enable IPv4 forwarding: %w", err)
		}
		rm.logger.Info("IPv4 forwarding enabled")
	}

	if rm.options.EnableIPv6Forward {
		if err := rm.forwardManager.EnableIPv6Forward(); err != nil {
			rm.logger.Error("Failed to enable IPv6 forwarding", zap.Error(err))
			return fmt.Errorf("failed to enable IPv6 forwarding: %w", err)
		}
		rm.logger.Info("IPv6 forwarding enabled")
	}

	// 发现现有的路由和规则
	if err := rm.discoverExistingRoutes(ctx); err != nil {
		rm.logger.Error("Failed to discover existing routes", zap.Error(err))
		return fmt.Errorf("failed to discover existing routes: %w", err)
	}

	if err := rm.discoverExistingRules(ctx); err != nil {
		rm.logger.Error("Failed to discover existing rules", zap.Error(err))
		return fmt.Errorf("failed to discover existing rules: %w", err)
	}

	// 启动监控和事件处理
	if rm.options.MetricsEnabled {
		go rm.metricsCollector(ctx)
	}

	if rm.options.EventsEnabled {
		go rm.eventProcessor(ctx)
	}

	rm.running = true
	rm.publishEvent(EventRouteAdded, nil, nil, "Route manager started successfully", nil)

	rm.logger.Info("Route manager started successfully")
	return nil
}

// Stop 停止路由管理器
func (rm *routeManager) Stop(ctx context.Context) error {
	rm.runningMu.Lock()
	defer rm.runningMu.Unlock()

	if !rm.running {
		return fmt.Errorf("route manager is not running")
	}

	rm.logger.Info("Stopping route manager")

	// 发送停止信号
	close(rm.stopChan)

	rm.running = false
	rm.publishEvent(EventRouteDeleted, nil, nil, "Route manager stopped successfully", nil)

	rm.logger.Info("Route manager stopped successfully")
	return nil
}

// Shutdown 关闭路由管理器
func (rm *routeManager) Shutdown(ctx context.Context) error {
	rm.logger.Info("Shutting down route manager")

	// 先停止管理器
	if err := rm.Stop(ctx); err != nil {
		// 如果管理器没有运行，这是正常情况，不记录错误
		if !strings.Contains(err.Error(), "not running") {
			rm.logger.Error("Failed to stop route manager during shutdown", zap.Error(err))
		} else {
			rm.logger.Debug("Route manager was already stopped")
		}
		// 继续关闭过程，不返回错误
	}

	// 等待所有后台goroutine完成
	select {
	case <-time.After(5 * time.Second):
		rm.logger.Warn("Timeout waiting for background processes to stop")
	case <-ctx.Done():
		rm.logger.Warn("Context cancelled during shutdown")
	}

	// 关闭事件通道（如果还未关闭）
	if rm.eventChan != nil {
		select {
		case <-rm.eventChan:
			// 通道已关闭
		default:
			close(rm.eventChan)
		}
		rm.eventChan = nil
	}

	rm.logger.Info("Route manager shutdown completed")
	return nil
}

// GetForwardManager 获取转发管理器
func (rm *routeManager) GetForwardManager() ForwardManager {
	return rm.forwardManager
}

// GetNamespaceManager 获取命名空间路由管理器
func (rm *routeManager) GetNamespaceManager() NamespaceRouteManager {
	return rm.namespaceManager
}

// AddRoute 添加路由
func (rm *routeManager) AddRoute(ctx context.Context, route *RouteConfig) error {
	if route == nil {
		return fmt.Errorf("route config cannot be nil")
	}

	// 验证路由配置
	if err := rm.validateRouteConfig(route); err != nil {
		return fmt.Errorf("invalid route config: %w", err)
	}

	rm.routesMu.Lock()
	defer rm.routesMu.Unlock()

	// 构建路由键
	routeKey := rm.buildRouteKey(route)

	// 检查路由是否已存在
	if _, exists := rm.routes[routeKey]; exists {
		return &Error{
			Code:    ErrRouteExists,
			Message: "Route already exists",
			Details: routeKey,
		}
	}

	rm.logger.Info("Adding route",
		zap.String("destination", FormatDestination(route.Destination)),
		zap.String("gateway", route.Gateway.String()),
		zap.String("interface", route.Interface),
		zap.Int("table", route.Table))

	// 创建netlink路由
	netlinkRoute, err := rm.buildNetlinkRoute(route)
	if err != nil {
		return fmt.Errorf("failed to build netlink route: %w", err)
	}

	// 添加路由到内核
	if err := netlink.RouteAdd(netlinkRoute); err != nil {
		return fmt.Errorf("failed to add route: %w", err)
	}

	// 创建路由信息对象
	routeInfo := &RouteInfo{
		RouteConfig: route,
		State:       RouteStateActive,
		LastUpdated: time.Now(),
	}

	// 存储到缓存
	rm.routes[routeKey] = routeInfo

	// 发布事件
	rm.publishEvent(EventRouteAdded, routeInfo, nil, "Route added successfully", route)

	rm.logger.Info("Route added successfully", zap.String("key", routeKey))
	return nil
}

// DeleteRoute 删除路由
func (rm *routeManager) DeleteRoute(ctx context.Context, route *RouteConfig) error {
	if route == nil {
		return fmt.Errorf("route config cannot be nil")
	}

	rm.routesMu.Lock()
	defer rm.routesMu.Unlock()

	// 构建路由键
	routeKey := rm.buildRouteKey(route)

	// 检查路由是否存在
	routeInfo, exists := rm.routes[routeKey]
	if !exists {
		return &Error{
			Code:    ErrRouteNotFound,
			Message: "Route not found",
			Details: routeKey,
		}
	}

	rm.logger.Info("Deleting route", zap.String("key", routeKey))

	// 创建netlink路由
	netlinkRoute, err := rm.buildNetlinkRoute(route)
	if err != nil {
		return fmt.Errorf("failed to build netlink route: %w", err)
	}

	// 从内核删除路由
	if err := netlink.RouteDel(netlinkRoute); err != nil {
		return fmt.Errorf("failed to delete route: %w", err)
	}

	// 从缓存中删除
	delete(rm.routes, routeKey)

	// 发布事件
	rm.publishEvent(EventRouteDeleted, routeInfo, nil, "Route deleted successfully", route)

	rm.logger.Info("Route deleted successfully", zap.String("key", routeKey))
	return nil
}

// GetRoute 获取路由信息
func (rm *routeManager) GetRoute(ctx context.Context, destination string) (*RouteInfo, error) {
	dest, err := ParseDestination(destination)
	if err != nil {
		return nil, fmt.Errorf("invalid destination: %w", err)
	}

	rm.routesMu.RLock()
	defer rm.routesMu.RUnlock()

	// 查找匹配的路由
	for _, routeInfo := range rm.routes {
		if routeInfo.Destination != nil && dest != nil {
			if routeInfo.Destination.String() == dest.String() {
				return routeInfo, nil
			}
		} else if routeInfo.Destination == nil && dest == nil {
			// 都是默认路由
			return routeInfo, nil
		}
	}

	return nil, &Error{
		Code:    ErrRouteNotFound,
		Message: "Route not found",
		Details: destination,
	}
}

// ListRoutes 列出指定表的所有路由
func (rm *routeManager) ListRoutes(ctx context.Context, table int) ([]*RouteInfo, error) {
	rm.routesMu.RLock()
	defer rm.routesMu.RUnlock()

	var routes []*RouteInfo
	for _, routeInfo := range rm.routes {
		if routeInfo.Table == table || (table == 0 && routeInfo.Table == rm.options.DefaultTable) {
			routes = append(routes, routeInfo)
		}
	}

	return routes, nil
}

// ListAllRoutes 列出所有路由
func (rm *routeManager) ListAllRoutes(ctx context.Context) ([]*RouteInfo, error) {
	rm.routesMu.RLock()
	defer rm.routesMu.RUnlock()

	routes := make([]*RouteInfo, 0, len(rm.routes))
	for _, routeInfo := range rm.routes {
		routes = append(routes, routeInfo)
	}

	return routes, nil
}

// FlushTable 清空指定路由表
func (rm *routeManager) FlushTable(ctx context.Context, table int) error {
	if table <= 0 {
		table = rm.options.DefaultTable
	}

	rm.logger.Info("Flushing route table", zap.Int("table", table))

	rm.routesMu.Lock()
	defer rm.routesMu.Unlock()

	// 收集需要删除的路由
	var routesToDelete []string
	for key, routeInfo := range rm.routes {
		if routeInfo.Table == table {
			routesToDelete = append(routesToDelete, key)
		}
	}

	// 删除路由
	for _, key := range routesToDelete {
		routeInfo := rm.routes[key]

		netlinkRoute, err := rm.buildNetlinkRoute(routeInfo.RouteConfig)
		if err != nil {
			rm.logger.Error("Failed to build netlink route for deletion", zap.String("key", key), zap.Error(err))
			continue
		}

		if err := netlink.RouteDel(netlinkRoute); err != nil {
			rm.logger.Error("Failed to delete route from kernel", zap.String("key", key), zap.Error(err))
			continue
		}

		delete(rm.routes, key)
		rm.logger.Debug("Route deleted from table", zap.String("key", key), zap.Int("table", table))
	}

	rm.logger.Info("Route table flushed successfully", zap.Int("table", table), zap.Int("deleted_count", len(routesToDelete)))
	return nil
}

// ListTables 列出所有包含路由的表
func (rm *routeManager) ListTables(ctx context.Context) ([]int, error) {
	rm.routesMu.RLock()
	defer rm.routesMu.RUnlock()

	tableSet := make(map[int]bool)
	for _, routeInfo := range rm.routes {
		tableSet[routeInfo.Table] = true
	}

	tables := make([]int, 0, len(tableSet))
	for table := range tableSet {
		tables = append(tables, table)
	}

	return tables, nil
}

// SetDefaultRoute 设置默认路由
func (rm *routeManager) SetDefaultRoute(ctx context.Context, gateway string, table int) error {
	if table <= 0 {
		table = rm.options.DefaultTable
	}

	gw := net.ParseIP(gateway)
	if gw == nil {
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

	return rm.AddRoute(ctx, route)
}

// GetDefaultRoute 获取默认路由
func (rm *routeManager) GetDefaultRoute(ctx context.Context, table int) (*RouteInfo, error) {
	if table <= 0 {
		table = rm.options.DefaultTable
	}

	rm.routesMu.RLock()
	defer rm.routesMu.RUnlock()

	for _, routeInfo := range rm.routes {
		if routeInfo.Table == table && IsDefaultRoute(routeInfo.Destination) {
			return routeInfo, nil
		}
	}

	return nil, &Error{
		Code:    ErrRouteNotFound,
		Message: "Default route not found",
		Details: fmt.Sprintf("table %d", table),
	}
}

// DeleteDefaultRoute 删除默认路由
func (rm *routeManager) DeleteDefaultRoute(ctx context.Context, table int) error {
	if table <= 0 {
		table = rm.options.DefaultTable
	}

	defaultRoute, err := rm.GetDefaultRoute(ctx, table)
	if err != nil {
		return err
	}

	return rm.DeleteRoute(ctx, defaultRoute.RouteConfig)
}

// AddRule 添加路由规则
func (rm *routeManager) AddRule(ctx context.Context, rule *RuleConfig) error {
	if rule == nil {
		return fmt.Errorf("rule config cannot be nil")
	}

	// 验证规则配置
	if err := rm.validateRuleConfig(rule); err != nil {
		return fmt.Errorf("invalid rule config: %w", err)
	}

	rm.rulesMu.Lock()
	defer rm.rulesMu.Unlock()

	// 构建规则键
	ruleKey := rm.buildRuleKey(rule)

	// 检查规则是否已存在
	if _, exists := rm.rules[ruleKey]; exists {
		return &Error{
			Code:    ErrRuleExists,
			Message: "Rule already exists",
			Details: ruleKey,
		}
	}

	rm.logger.Info("Adding rule",
		zap.Int("priority", rule.Priority),
		zap.String("source", FormatDestination(rule.Source)),
		zap.String("destination", FormatDestination(rule.Destination)),
		zap.Int("table", rule.Table))

	// 创建netlink规则
	netlinkRule, err := rm.buildNetlinkRule(rule)
	if err != nil {
		return fmt.Errorf("failed to build netlink rule: %w", err)
	}

	// 添加规则到内核
	if err := netlink.RuleAdd(netlinkRule); err != nil {
		return fmt.Errorf("failed to add rule: %w", err)
	}

	// 创建规则信息对象
	ruleInfo := &RuleInfo{
		RuleConfig:  rule,
		State:       RuleStateActive,
		LastUpdated: time.Now(),
	}

	// 存储到缓存
	rm.rules[ruleKey] = ruleInfo

	// 发布事件
	rm.publishEvent(EventRuleAdded, nil, ruleInfo, "Rule added successfully", rule)

	rm.logger.Info("Rule added successfully", zap.String("key", ruleKey))
	return nil
}

// DeleteRule 删除路由规则
func (rm *routeManager) DeleteRule(ctx context.Context, rule *RuleConfig) error {
	if rule == nil {
		return fmt.Errorf("rule config cannot be nil")
	}

	rm.rulesMu.Lock()
	defer rm.rulesMu.Unlock()

	// 构建规则键
	ruleKey := rm.buildRuleKey(rule)

	// 检查规则是否存在
	ruleInfo, exists := rm.rules[ruleKey]
	if !exists {
		return &Error{
			Code:    ErrRuleNotFound,
			Message: "Rule not found",
			Details: ruleKey,
		}
	}

	rm.logger.Info("Deleting rule", zap.String("key", ruleKey))

	// 创建netlink规则
	netlinkRule, err := rm.buildNetlinkRule(rule)
	if err != nil {
		return fmt.Errorf("failed to build netlink rule: %w", err)
	}

	// 从内核删除规则
	if err := netlink.RuleDel(netlinkRule); err != nil {
		return fmt.Errorf("failed to delete rule: %w", err)
	}

	// 从缓存中删除
	delete(rm.rules, ruleKey)

	// 发布事件
	rm.publishEvent(EventRuleDeleted, nil, ruleInfo, "Rule deleted successfully", rule)

	rm.logger.Info("Rule deleted successfully", zap.String("key", ruleKey))
	return nil
}

// ListRules 列出所有路由规则
func (rm *routeManager) ListRules(ctx context.Context) ([]*RuleInfo, error) {
	rm.rulesMu.RLock()
	defer rm.rulesMu.RUnlock()

	rules := make([]*RuleInfo, 0, len(rm.rules))
	for _, ruleInfo := range rm.rules {
		rules = append(rules, ruleInfo)
	}

	return rules, nil
}

// 内部方法

// validateRouteConfig 验证路由配置
func (rm *routeManager) validateRouteConfig(route *RouteConfig) error {
	// 验证表ID
	if route.Table < 0 || route.Table > MaxTableID {
		return fmt.Errorf("invalid table ID: %d", route.Table)
	}
	if route.Table == 0 {
		route.Table = rm.options.DefaultTable
	}

	// 验证网关地址
	if route.Gateway != nil && route.Gateway.IsUnspecified() {
		return fmt.Errorf("gateway address cannot be unspecified")
	}

	// 验证接口名称
	if route.Interface != "" {
		_, err := netlink.LinkByName(route.Interface)
		if err != nil {
			return &Error{
				Code:    ErrInvalidInterface,
				Message: "Interface not found",
				Details: route.Interface,
			}
		}
	}

	// 设置默认值
	if route.Type == 0 {
		route.Type = RouteTypeUnicast
	}
	if route.Protocol == 0 {
		route.Protocol = RouteProtocolStatic
	}
	if route.Scope == 0 {
		if IsDefaultRoute(route.Destination) {
			route.Scope = RouteScopeUniverse
		} else {
			route.Scope = RouteScopeLink
		}
	}

	return nil
}

// validateRuleConfig 验证规则配置
func (rm *routeManager) validateRuleConfig(rule *RuleConfig) error {
	// 验证优先级
	if rule.Priority < 0 || rule.Priority > 2147483647 {
		return fmt.Errorf("invalid priority: %d", rule.Priority)
	}

	// 验证表ID
	if rule.Table < 0 || rule.Table > MaxTableID {
		return fmt.Errorf("invalid table ID: %d", rule.Table)
	}

	// 验证动作
	if rule.Action < RuleActionToTable || rule.Action > RuleActionBlackhole {
		return fmt.Errorf("invalid rule action: %d", rule.Action)
	}

	// 验证接口名称
	if rule.InInterface != "" {
		_, err := netlink.LinkByName(rule.InInterface)
		if err != nil {
			return &Error{
				Code:    ErrInvalidInterface,
				Message: "Input interface not found",
				Details: rule.InInterface,
			}
		}
	}

	if rule.OutInterface != "" {
		_, err := netlink.LinkByName(rule.OutInterface)
		if err != nil {
			return &Error{
				Code:    ErrInvalidInterface,
				Message: "Output interface not found",
				Details: rule.OutInterface,
			}
		}
	}

	return nil
}

// buildRouteKey 构建路由键
func (rm *routeManager) buildRouteKey(route *RouteConfig) string {
	dest := FormatDestination(route.Destination)
	gateway := "none"
	if route.Gateway != nil {
		gateway = route.Gateway.String()
	}
	return fmt.Sprintf("%s-%s-%d", dest, gateway, route.Table)
}

// buildRuleKey 构建规则键
func (rm *routeManager) buildRuleKey(rule *RuleConfig) string {
	return fmt.Sprintf("%d-%d-%d", rule.Priority, int(rule.Action), rule.Table)
}

// buildNetlinkRoute 构建netlink路由对象
func (rm *routeManager) buildNetlinkRoute(route *RouteConfig) (*netlink.Route, error) {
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

	// 设置优先级（度量值）
	if route.Metric > 0 {
		netlinkRoute.Priority = route.Metric
	}

	return netlinkRoute, nil
}

// buildNetlinkRule 构建netlink规则对象
func (rm *routeManager) buildNetlinkRule(rule *RuleConfig) (*netlink.Rule, error) {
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

// discoverExistingRoutes 发现现有路由
func (rm *routeManager) discoverExistingRoutes(ctx context.Context) error {
	routes, err := netlink.RouteList(nil, netlink.FAMILY_ALL)
	if err != nil {
		return fmt.Errorf("failed to list routes: %w", err)
	}

	rm.routesMu.Lock()
	defer rm.routesMu.Unlock()

	for _, netlinkRoute := range routes {
		// 跳过本地表的路由
		if netlinkRoute.Table == LocalTable {
			continue
		}

		routeConfig := &RouteConfig{
			Destination: netlinkRoute.Dst,
			Gateway:     netlinkRoute.Gw,
			Table:       netlinkRoute.Table,
			Priority:    netlinkRoute.Priority,
			Metric:      netlinkRoute.Priority, // 使用Priority作为Metric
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

		routeKey := rm.buildRouteKey(routeConfig)
		rm.routes[routeKey] = routeInfo
	}

	rm.logger.Info("Discovered existing routes", zap.Int("count", len(rm.routes)))
	return nil
}

// discoverExistingRules 发现现有规则
func (rm *routeManager) discoverExistingRules(ctx context.Context) error {
	rules, err := netlink.RuleList(netlink.FAMILY_ALL)
	if err != nil {
		return fmt.Errorf("failed to list rules: %w", err)
	}

	rm.rulesMu.Lock()
	defer rm.rulesMu.Unlock()

	for _, netlinkRule := range rules {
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

		ruleKey := rm.buildRuleKey(ruleConfig)
		rm.rules[ruleKey] = ruleInfo
	}

	rm.logger.Info("Discovered existing rules", zap.Int("count", len(rm.rules)))
	return nil
}

// publishEvent 发布事件
func (rm *routeManager) publishEvent(eventType EventType, route *RouteInfo, rule *RuleInfo, message string, data interface{}) {
	if !rm.options.EventsEnabled {
		return
	}

	event := &Event{
		Type:      eventType,
		Route:     route,
		Rule:      rule,
		Message:   message,
		Timestamp: time.Now(),
		Data:      data,
	}

	select {
	case rm.eventChan <- event:
	default:
		rm.logger.Warn("Event channel is full, dropping event", zap.String("type", string(eventType)))
	}
}

// eventProcessor 事件处理器
func (rm *routeManager) eventProcessor(ctx context.Context) {
	for {
		select {
		case event := <-rm.eventChan:
			rm.logger.Debug("Processing event",
				zap.String("type", string(event.Type)),
				zap.String("message", event.Message))

			// 这里可以添加事件处理逻辑，如发送到外部系统、记录到数据库等

		case <-rm.stopChan:
			rm.logger.Info("Event processor stopped")
			return

		case <-ctx.Done():
			rm.logger.Info("Event processor context cancelled")
			return
		}
	}
}

// metricsCollector 指标收集器
func (rm *routeManager) metricsCollector(ctx context.Context) {
	ticker := time.NewTicker(rm.options.MetricsInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			rm.collectMetrics(ctx)

		case <-rm.stopChan:
			rm.logger.Info("Metrics collector stopped")
			return

		case <-ctx.Done():
			rm.logger.Info("Metrics collector context cancelled")
			return
		}
	}
}

// collectMetrics 收集指标
func (rm *routeManager) collectMetrics(ctx context.Context) {
	rm.routesMu.RLock()
	routeCount := len(rm.routes)
	rm.routesMu.RUnlock()

	rm.rulesMu.RLock()
	ruleCount := len(rm.rules)
	rm.rulesMu.RUnlock()

	rm.logger.Debug("Metrics collection completed",
		zap.Int("routes", routeCount),
		zap.Int("rules", ruleCount))
}

// initLogger 初始化日志记录器
func initLogger(level, file string) (*zap.Logger, error) {
	config := zap.NewProductionConfig()

	// 设置日志级别
	switch level {
	case "debug":
		config.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
	case "info":
		config.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	case "warn":
		config.Level = zap.NewAtomicLevelAt(zap.WarnLevel)
	case "error":
		config.Level = zap.NewAtomicLevelAt(zap.ErrorLevel)
	default:
		config.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	}

	// 设置输出文件
	if file != "" {
		config.OutputPaths = []string{file}
		config.ErrorOutputPaths = []string{file}
	}

	return config.Build()
}
