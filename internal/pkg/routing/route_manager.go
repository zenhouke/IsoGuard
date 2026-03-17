//go:build linux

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
	"golang.org/x/sys/unix"
)

type routeManager struct {
	forwardManager   ForwardManager
	namespaceManager NamespaceRouteManager
	routes           map[string]*RouteInfo
	rules            map[string]*RuleInfo
	routesMu         sync.RWMutex
	rulesMu          sync.RWMutex
	options          *ManagerOptions
	eventChan        chan *Event
	stopChan         chan struct{}
	logger           *zap.Logger
	running          bool
	runningMu        sync.RWMutex
}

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
	if options.DefaultTable <= 0 {
		options.DefaultTable = DefaultTable
	}
	if options.MetricsInterval <= 0 {
		options.MetricsInterval = DefaultMetricsInterval
	}
	if options.EventBufferSize <= 0 {
		options.EventBufferSize = DefaultEventBufferSize
	}
	logger, err := initLogger(options.LogLevel, options.LogFile)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize logger: %w", err)
	}
	forwardManager, err := NewForwardManager(logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create forward manager: %w", err)
	}
	namespaceManager, err := NewNamespaceRouteManager(logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create namespace route manager: %w", err)
	}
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
func (rm *routeManager) Start(ctx context.Context) error {
	rm.runningMu.Lock()
	defer rm.runningMu.Unlock()
	if rm.running {
		return fmt.Errorf("route manager is already running")
	}
	rm.logger.Info("Starting route manager")
	if rm.options.EnableIPv4Forward {
		if err := rm.forwardManager.EnableIPv4Forward(); err != nil {
			return fmt.Errorf("failed to enable IPv4 forwarding: %w", err)
		}
		rm.logger.Info("IPv4 forwarding enabled")
	}
	if rm.options.EnableIPv6Forward {
		if err := rm.forwardManager.EnableIPv6Forward(); err != nil {
			return fmt.Errorf("failed to enable IPv6 forwarding: %w", err)
		}
		rm.logger.Info("IPv6 forwarding enabled")
	}
	if err := rm.discoverExistingRoutes(ctx); err != nil {
		return fmt.Errorf("failed to discover existing routes: %w", err)
	}
	if err := rm.discoverExistingRules(ctx); err != nil {
		return fmt.Errorf("failed to discover existing rules: %w", err)
	}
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
func (rm *routeManager) Stop(ctx context.Context) error {
	rm.runningMu.Lock()
	defer rm.runningMu.Unlock()
	if !rm.running {
		return fmt.Errorf("route manager is not running")
	}
	rm.logger.Info("Stopping route manager")
	close(rm.stopChan)
	rm.running = false
	rm.publishEvent(EventRouteDeleted, nil, nil, "Route manager stopped successfully", nil)
	rm.logger.Info("Route manager stopped successfully")
	return nil
}
func (rm *routeManager) Shutdown(ctx context.Context) error {
	rm.logger.Info("Shutting down route manager")
	if err := rm.Stop(ctx); err != nil {
		if strings.Contains(err.Error(), "not running") {
			rm.logger.Debug("Route manager was already stopped")
		} else {
			rm.logger.Error("Failed to stop route manager during shutdown", zap.Error(err))
		}
	}
	select {
	case <-time.After(5 * time.Second):
		rm.logger.Warn("Timeout waiting for background processes to stop")
	case <-ctx.Done():
		rm.logger.Warn("Context cancelled during shutdown")
	}
	if rm.eventChan != nil {
		select {
		case <-rm.eventChan:
		default:
			close(rm.eventChan)
		}
		rm.eventChan = nil
	}
	rm.logger.Info("Route manager shutdown completed")
	return nil
}
func (rm *routeManager) GetForwardManager() ForwardManager {
	return rm.forwardManager
}
func (rm *routeManager) GetNamespaceManager() NamespaceRouteManager {
	return rm.namespaceManager
}
func (rm *routeManager) AddRoute(ctx context.Context, route *RouteConfig) error {
	if route == nil {
		return fmt.Errorf("route config cannot be nil")
	}
	if err := rm.validateRouteConfig(route); err != nil {
		return fmt.Errorf("invalid route config: %w", err)
	}
	rm.routesMu.Lock()
	defer rm.routesMu.Unlock()
	routeKey := rm.buildRouteKey(route)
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
	netlinkRoute, err := rm.buildNetlinkRoute(route)
	if err != nil {
		return fmt.Errorf("failed to build netlink route: %w", err)
	}
	if err := netlink.RouteAdd(netlinkRoute); err != nil {
		return fmt.Errorf("failed to add route: %w", err)
	}
	routeInfo := &RouteInfo{
		RouteConfig: route,
		State:       RouteStateActive,
		LastUpdated: time.Now(),
	}
	rm.routes[routeKey] = routeInfo
	rm.publishEvent(EventRouteAdded, routeInfo, nil, "Route added successfully", route)
	rm.logger.Info("Route added successfully", zap.String("key", routeKey))
	return nil
}
func (rm *routeManager) DeleteRoute(ctx context.Context, route *RouteConfig) error {
	if route == nil {
		return fmt.Errorf("route config cannot be nil")
	}
	rm.routesMu.Lock()
	defer rm.routesMu.Unlock()
	routeKey := rm.buildRouteKey(route)
	routeInfo, exists := rm.routes[routeKey]
	if !exists {
		return &Error{
			Code:    ErrRouteNotFound,
			Message: "Route not found",
			Details: routeKey,
		}
	}
	rm.logger.Info("Deleting route", zap.String("key", routeKey))
	netlinkRoute, err := rm.buildNetlinkRoute(route)
	if err != nil {
		return fmt.Errorf("failed to build netlink route: %w", err)
	}
	if err := netlink.RouteDel(netlinkRoute); err != nil {
		return fmt.Errorf("failed to delete route: %w", err)
	}
	delete(rm.routes, routeKey)
	rm.publishEvent(EventRouteDeleted, routeInfo, nil, "Route deleted successfully", route)
	rm.logger.Info("Route deleted successfully", zap.String("key", routeKey))
	return nil
}
func (rm *routeManager) GetRoute(ctx context.Context, destination string) (*RouteInfo, error) {
	dest, err := ParseDestination(destination)
	if err != nil {
		return nil, fmt.Errorf("invalid destination: %w", err)
	}
	rm.routesMu.RLock()
	defer rm.routesMu.RUnlock()
	for _, routeInfo := range rm.routes {
		if routeInfo.Destination != nil && dest != nil {
			if routeInfo.Destination.String() == dest.String() {
				return routeInfo, nil
			}
		} else if routeInfo.Destination == nil && dest == nil {
			return routeInfo, nil
		}
	}
	return nil, &Error{
		Code:    ErrRouteNotFound,
		Message: "Route not found",
		Details: destination,
	}
}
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
func (rm *routeManager) ListAllRoutes(ctx context.Context) ([]*RouteInfo, error) {
	rm.routesMu.RLock()
	defer rm.routesMu.RUnlock()
	routes := make([]*RouteInfo, 0, len(rm.routes))
	for _, routeInfo := range rm.routes {
		routes = append(routes, routeInfo)
	}
	return routes, nil
}
func (rm *routeManager) FlushTable(ctx context.Context, table int) error {
	if table <= 0 {
		table = rm.options.DefaultTable
	}
	rm.logger.Info("Flushing route table", zap.Int("table", table))
	rm.routesMu.Lock()
	defer rm.routesMu.Unlock()
	var routesToDelete []string
	for key, routeInfo := range rm.routes {
		if routeInfo.Table == table {
			routesToDelete = append(routesToDelete, key)
		}
	}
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
		Destination: nil,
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
func (rm *routeManager) AddRule(ctx context.Context, rule *RuleConfig) error {
	if rule == nil {
		return fmt.Errorf("rule config cannot be nil")
	}
	if err := rm.validateRuleConfig(rule); err != nil {
		return fmt.Errorf("invalid rule config: %w", err)
	}
	rm.rulesMu.Lock()
	defer rm.rulesMu.Unlock()
	ruleKey := rm.buildRuleKey(rule)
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
	netlinkRule, err := rm.buildNetlinkRule(rule)
	if err != nil {
		return fmt.Errorf("failed to build netlink rule: %w", err)
	}
	if err := netlink.RuleAdd(netlinkRule); err != nil {
		return fmt.Errorf("failed to add rule: %w", err)
	}
	ruleInfo := &RuleInfo{
		RuleConfig:  rule,
		State:       RuleStateActive,
		LastUpdated: time.Now(),
	}
	rm.rules[ruleKey] = ruleInfo
	rm.publishEvent(EventRuleAdded, nil, ruleInfo, "Rule added successfully", rule)
	rm.logger.Info("Rule added successfully", zap.String("key", ruleKey))
	return nil
}
func (rm *routeManager) DeleteRule(ctx context.Context, rule *RuleConfig) error {
	if rule == nil {
		return fmt.Errorf("rule config cannot be nil")
	}
	rm.rulesMu.Lock()
	defer rm.rulesMu.Unlock()
	ruleKey := rm.buildRuleKey(rule)
	ruleInfo, exists := rm.rules[ruleKey]
	if !exists {
		return &Error{
			Code:    ErrRuleNotFound,
			Message: "Rule not found",
			Details: ruleKey,
		}
	}
	rm.logger.Info("Deleting rule", zap.String("key", ruleKey))
	netlinkRule, err := rm.buildNetlinkRule(rule)
	if err != nil {
		return fmt.Errorf("failed to build netlink rule: %w", err)
	}
	if err := netlink.RuleDel(netlinkRule); err != nil {
		return fmt.Errorf("failed to delete rule: %w", err)
	}
	delete(rm.rules, ruleKey)
	rm.publishEvent(EventRuleDeleted, nil, ruleInfo, "Rule deleted successfully", rule)
	rm.logger.Info("Rule deleted successfully", zap.String("key", ruleKey))
	return nil
}
func (rm *routeManager) ListRules(ctx context.Context) ([]*RuleInfo, error) {
	rm.rulesMu.RLock()
	defer rm.rulesMu.RUnlock()
	rules := make([]*RuleInfo, 0, len(rm.rules))
	for _, ruleInfo := range rm.rules {
		rules = append(rules, ruleInfo)
	}
	return rules, nil
}
func (rm *routeManager) validateRouteConfig(route *RouteConfig) error {
	if route.Table < 0 || route.Table > MaxTableID {
		return fmt.Errorf("invalid table ID: %d", route.Table)
	}
	if route.Table == 0 {
		route.Table = rm.options.DefaultTable
	}
	if route.Gateway != nil && route.Gateway.IsUnspecified() {
		return fmt.Errorf("gateway address cannot be unspecified")
	}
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
func (rm *routeManager) validateRuleConfig(rule *RuleConfig) error {
	if rule.Priority < 0 || rule.Priority > 2147483647 {
		return fmt.Errorf("invalid priority: %d", rule.Priority)
	}
	if rule.Table < 0 || rule.Table > MaxTableID {
		return fmt.Errorf("invalid table ID: %d", rule.Table)
	}
	if rule.Action < RuleActionToTable || rule.Action > RuleActionBlackhole {
		return fmt.Errorf("invalid rule action: %d", rule.Action)
	}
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
func (rm *routeManager) buildRouteKey(route *RouteConfig) string {
	dest := FormatDestination(route.Destination)
	gateway := "none"
	if route.Gateway != nil {
		gateway = route.Gateway.String()
	}
	return fmt.Sprintf("%s-%s-%d", dest, gateway, route.Table)
}
func (rm *routeManager) buildRuleKey(rule *RuleConfig) string {
	source := FormatDestination(rule.Source)
	destination := FormatDestination(rule.Destination)
	return fmt.Sprintf("%d-%d-%d-%s-%s", rule.Priority, int(rule.Action), rule.Table, source, destination)
}
func (rm *routeManager) buildNetlinkRoute(route *RouteConfig) (*netlink.Route, error) {
	netlinkRoute := &netlink.Route{
		Dst:      route.Destination,
		Gw:       route.Gateway,
		Table:    route.Table,
		Priority: route.Priority,
		Type:     RouteTypeToNetlink(route.Type),
	}
	if route.Interface != "" {
		link, err := netlink.LinkByName(route.Interface)
		if err != nil {
			return nil, fmt.Errorf("failed to find interface %s: %w", route.Interface, err)
		}
		netlinkRoute.LinkIndex = link.Attrs().Index
	}
	if route.Source != nil {
		netlinkRoute.Src = route.Source.IP
	}
	if route.Metric > 0 {
		netlinkRoute.Priority = route.Metric
	}
	return netlinkRoute, nil
}
func (rm *routeManager) buildNetlinkRule(rule *RuleConfig) (*netlink.Rule, error) {
	netlinkRule := netlink.NewRule()
	netlinkRule.Priority = rule.Priority
	netlinkRule.Table = rule.Table
	netlinkRule.Src = rule.Source
	netlinkRule.Dst = rule.Destination
	if rule.InInterface != "" {
		netlinkRule.IifName = rule.InInterface
	}
	if rule.OutInterface != "" {
		netlinkRule.OifName = rule.OutInterface
	}
	if rule.TOS > 0 {
		netlinkRule.Tos = uint(rule.TOS)
	}
	if rule.FwMark > 0 {
		netlinkRule.Mark = uint32(rule.FwMark)
		if rule.FwMask > 0 {
			mask := uint32(rule.FwMask)
			netlinkRule.Mask = &mask
		}
	}
	if rule.Flow > 0 {
		netlinkRule.Flow = rule.Flow
	}
	return netlinkRule, nil
}
func (rm *routeManager) discoverExistingRoutes(ctx context.Context) error {
	routes, err := netlink.RouteList(nil, unix.AF_UNSPEC)
	if err != nil {
		return fmt.Errorf("failed to list routes: %w", err)
	}
	rm.routesMu.Lock()
	defer rm.routesMu.Unlock()
	for _, netlinkRoute := range routes {
		if netlinkRoute.Table == LocalTable {
			continue
		}
		routeConfig := &RouteConfig{
			Destination: netlinkRoute.Dst,
			Gateway:     netlinkRoute.Gw,
			Table:       netlinkRoute.Table,
			Priority:    netlinkRoute.Priority,
			Metric:      netlinkRoute.Priority,
			Type:        NetlinkToRouteType(netlinkRoute.Type),
			Protocol:    RouteProtocol(netlinkRoute.Protocol),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		if netlinkRoute.LinkIndex > 0 {
			link, err := netlink.LinkByIndex(netlinkRoute.LinkIndex)
			if err == nil {
				routeConfig.Interface = link.Attrs().Name
			}
		}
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
func (rm *routeManager) discoverExistingRules(ctx context.Context) error {
	rules, err := netlink.RuleList(unix.AF_UNSPEC)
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
			Action:    RuleActionToTable,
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
func (rm *routeManager) eventProcessor(ctx context.Context) {
	for {
		select {
		case event := <-rm.eventChan:
			rm.logger.Debug("Processing event",
				zap.String("type", string(event.Type)),
				zap.String("message", event.Message))
		case <-rm.stopChan:
			rm.logger.Info("Event processor stopped")
			return
		case <-ctx.Done():
			rm.logger.Info("Event processor context cancelled")
			return
		}
	}
}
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
func initLogger(level, file string) (*zap.Logger, error) {
	config := zap.NewProductionConfig()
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
	if file != "" {
		config.OutputPaths = []string{file}
		config.ErrorOutputPaths = []string{file}
	}
	return config.Build()
}
