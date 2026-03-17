//go:build linux

package routing

import (
	"context"
	"fmt"
	"net"
	"sync"
	"time"

	nsutil "isoguard/internal/pkg/netns"

	"github.com/vishvananda/netlink"
	"github.com/vishvananda/netns"
	"go.uber.org/zap"
	"golang.org/x/sys/unix"
)

type namespaceRouteManager struct {
	namespaceRoutes   map[string]*NamespaceRouteInfo
	namespaceRoutesMu sync.RWMutex
	logger            *zap.Logger
	currentNS         netns.NsHandle
}

func NewNamespaceRouteManager(logger *zap.Logger) (NamespaceRouteManager, error) {
	if logger == nil {
		var err error
		logger, err = initLogger("info", "")
		if err != nil {
			return nil, fmt.Errorf("failed to create default logger: %w", err)
		}
	}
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
		netlinkRoute, err := nrm.buildNetlinkRoute(route)
		if err != nil {
			return fmt.Errorf("failed to build netlink route: %w", err)
		}
		if err := netlink.RouteAdd(netlinkRoute); err != nil {
			return fmt.Errorf("failed to add route in namespace %s: %w", namespace, err)
		}
		return nil
	})
}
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
		netlinkRoute, err := nrm.buildNetlinkRoute(route)
		if err != nil {
			return fmt.Errorf("failed to build netlink route: %w", err)
		}
		if err := netlink.RouteDel(netlinkRoute); err != nil {
			return fmt.Errorf("failed to delete route in namespace %s: %w", namespace, err)
		}
		return nil
	})
}
func (nrm *namespaceRouteManager) ListRoutesInNamespace(ctx context.Context, namespace string, table int) ([]*RouteInfo, error) {
	if namespace == "" {
		return nil, fmt.Errorf("namespace cannot be empty")
	}
	var routes []*RouteInfo
	err := nrm.executeInNamespace(namespace, func() error {
		netlinkRoutes, err := netlink.RouteList(nil, unix.AF_UNSPEC)
		if err != nil {
			return fmt.Errorf("failed to list routes: %w", err)
		}
		for _, netlinkRoute := range netlinkRoutes {
			if table > 0 && netlinkRoute.Table != table {
				continue
			}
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
		Destination: nil,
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
		netlinkRule, err := nrm.buildNetlinkRule(rule)
		if err != nil {
			return fmt.Errorf("failed to build netlink rule: %w", err)
		}
		if err := netlink.RuleAdd(netlinkRule); err != nil {
			return fmt.Errorf("failed to add rule in namespace %s: %w", namespace, err)
		}
		return nil
	})
}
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
		netlinkRule, err := nrm.buildNetlinkRule(rule)
		if err != nil {
			return fmt.Errorf("failed to build netlink rule: %w", err)
		}
		if err := netlink.RuleDel(netlinkRule); err != nil {
			return fmt.Errorf("failed to delete rule in namespace %s: %w", namespace, err)
		}
		return nil
	})
}
func (nrm *namespaceRouteManager) ListRulesInNamespace(ctx context.Context, namespace string) ([]*RuleInfo, error) {
	if namespace == "" {
		return nil, fmt.Errorf("namespace cannot be empty")
	}
	var rules []*RuleInfo
	err := nrm.executeInNamespace(namespace, func() error {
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
func (nrm *namespaceRouteManager) CreateNamespaceRoute(ctx context.Context, fromNS, toNS string, config *NamespaceRouteConfig) error {
	if fromNS == "" || toNS == "" {
		return fmt.Errorf("namespace names cannot be empty")
	}
	if config == nil {
		return fmt.Errorf("namespace route config cannot be nil")
	}
	nrm.namespaceRoutesMu.Lock()
	defer nrm.namespaceRoutesMu.Unlock()
	routeKey := nrm.buildNamespaceRouteKey(fromNS, toNS, config)
	if _, exists := nrm.namespaceRoutes[routeKey]; exists {
		return fmt.Errorf("namespace route already exists: %s", routeKey)
	}
	nrm.logger.Info("Creating namespace route",
		zap.String("from", fromNS),
		zap.String("to", toNS),
		zap.String("source_network", config.SourceNetwork.String()),
		zap.String("target_network", config.TargetNetwork.String()))
	for _, route := range config.Routes {
		if err := nrm.AddRouteInNamespace(ctx, fromNS, &route); err != nil {
			nrm.logger.Error("Failed to add route in source namespace",
				zap.String("namespace", fromNS), zap.Error(err))
		}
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
		}
	}
	routeInfo := &NamespaceRouteInfo{
		NamespaceRouteConfig: config,
		FromNamespace:        fromNS,
		ToNamespace:          toNS,
		State:                RouteStateActive,
		LastUpdated:          time.Now(),
	}
	nrm.namespaceRoutes[routeKey] = routeInfo
	nrm.logger.Info("Namespace route created successfully", zap.String("key", routeKey))
	return nil
}
func (nrm *namespaceRouteManager) DeleteNamespaceRoute(ctx context.Context, fromNS, toNS string, config *NamespaceRouteConfig) error {
	if fromNS == "" || toNS == "" {
		return fmt.Errorf("namespace names cannot be empty")
	}
	if config == nil {
		return fmt.Errorf("namespace route config cannot be nil")
	}
	nrm.namespaceRoutesMu.Lock()
	defer nrm.namespaceRoutesMu.Unlock()
	routeKey := nrm.buildNamespaceRouteKey(fromNS, toNS, config)
	if _, exists := nrm.namespaceRoutes[routeKey]; !exists {
		return fmt.Errorf("namespace route not found: %s", routeKey)
	}
	nrm.logger.Info("Deleting namespace route", zap.String("key", routeKey))
	nrm.cleanupNamespaceRoute(fromNS, toNS, config)
	delete(nrm.namespaceRoutes, routeKey)
	nrm.logger.Info("Namespace route deleted successfully", zap.String("key", routeKey))
	return nil
}
func (nrm *namespaceRouteManager) ListNamespaceRoutes(ctx context.Context) ([]*NamespaceRouteInfo, error) {
	nrm.namespaceRoutesMu.RLock()
	defer nrm.namespaceRoutesMu.RUnlock()
	routes := make([]*NamespaceRouteInfo, 0, len(nrm.namespaceRoutes))
	for _, route := range nrm.namespaceRoutes {
		routes = append(routes, route)
	}
	return routes, nil
}
func (nrm *namespaceRouteManager) executeInNamespace(namespace string, fn func() error) error {
	return nsutil.Execute(namespace, fn)
}
func (nrm *namespaceRouteManager) buildNetlinkRoute(route *RouteConfig) (*netlink.Route, error) {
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
	return netlinkRoute, nil
}
func (nrm *namespaceRouteManager) buildNetlinkRule(rule *RuleConfig) (*netlink.Rule, error) {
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
func (nrm *namespaceRouteManager) buildNamespaceRouteKey(fromNS, toNS string, config *NamespaceRouteConfig) string {
	return fmt.Sprintf("%s->%s:%s->%s",
		fromNS, toNS,
		config.SourceNetwork.String(),
		config.TargetNetwork.String())
}
func (nrm *namespaceRouteManager) cleanupNamespaceRoute(fromNS, toNS string, config *NamespaceRouteConfig) {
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
	nrm.cleanupVethPair(config.VethPair.Name1, config.VethPair.Name2)
}
func (nrm *namespaceRouteManager) cleanupVethPair(name1, name2 string) {
	if link, err := netlink.LinkByName(name1); err == nil {
		if err := netlink.LinkDel(link); err != nil {
			nrm.logger.Warn("Failed to delete veth interface",
				zap.String("interface", name1), zap.Error(err))
		}
	}
	nrm.logger.Debug("Veth pair cleanup completed",
		zap.String("name1", name1),
		zap.String("name2", name2))
}
