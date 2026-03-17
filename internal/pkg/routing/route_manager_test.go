//go:build linux

package routing

import (
	"net"
	"testing"
	"time"
)

func TestBuildRuleKeyIncludesSourceAndDestination(t *testing.T) {
	rm := &routeManager{}
	_, srcA, _ := net.ParseCIDR("10.0.0.0/24")
	_, srcB, _ := net.ParseCIDR("10.0.1.0/24")
	_, dst, _ := net.ParseCIDR("192.168.1.0/24")

	ruleA := &RuleConfig{Priority: 100, Action: RuleActionToTable, Table: 100, Source: srcA, Destination: dst}
	ruleB := &RuleConfig{Priority: 100, Action: RuleActionToTable, Table: 100, Source: srcB, Destination: dst}

	keyA := rm.buildRuleKey(ruleA)
	keyB := rm.buildRuleKey(ruleB)
	if keyA == keyB {
		t.Fatalf("expected different rule keys for different source networks, got %q", keyA)
	}
}

func TestNewRouteManager(t *testing.T) {
	tests := []struct {
		name        string
		options     *ManagerOptions
		expectError bool
	}{
		{
			name:    "default options",
			options: nil,
		},
		{
			name: "custom options",
			options: &ManagerOptions{
				DefaultTable:      100,
				MetricsInterval:   60 * time.Second,
				EventBufferSize:   500,
				EnableIPv4Forward: true,
				EnableIPv6Forward: false,
				LogLevel:          "debug",
			},
		},
		{
			name: "invalid table ID",
			options: &ManagerOptions{
				DefaultTable: -1,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager, err := NewRouteManager(tt.options)
			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
				return
			}
			if err != nil {
				t.Errorf("failed to create route manager: %v", err)
				return
			}
			if manager == nil {
				t.Errorf("manager is nil")
				return
			}
			if manager.GetForwardManager() == nil {
				t.Errorf("forward manager is nil")
			}
			if manager.GetNamespaceManager() == nil {
				t.Errorf("namespace manager is nil")
			}
		})
	}
}
func TestRouteConfig(t *testing.T) {
	_, dest, err := net.ParseCIDR("192.168.1.0/24")
	if err != nil {
		t.Fatalf("failed to parse destination network: %v", err)
	}
	gateway := net.ParseIP("192.168.1.1")
	route := &RouteConfig{
		Destination: dest,
		Gateway:     gateway,
		Interface:   "eth0",
		Table:       DefaultTable,
		Priority:    100,
		Metric:      50,
		Type:        RouteTypeUnicast,
		Protocol:    RouteProtocolStatic,
		Scope:       RouteScopeUniverse,
		Comment:     "test route",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if route.Comment == "" {
		t.Errorf("route comment is empty")
	}
	routeInfo := &RouteInfo{
		RouteConfig: route,
		State:       RouteStateActive,
		Flags:       RouteFlags(0),
		UseCount:    0,
		LastUpdated: time.Now(),
	}
	if routeInfo.State != RouteStateActive {
		t.Errorf("route state error: got %v, want %v", routeInfo.State, RouteStateActive)
	}
}
func TestRuleConfig(t *testing.T) {
	_, src, err := net.ParseCIDR("10.0.0.0/24")
	if err != nil {
		t.Fatalf("failed to parse source network: %v", err)
	}
	_, dest, err := net.ParseCIDR("192.168.1.0/24")
	if err != nil {
		t.Fatalf("failed to parse destination network: %v", err)
	}
	rule := &RuleConfig{
		Priority:     100,
		Source:       src,
		Destination:  dest,
		InInterface:  "eth0",
		OutInterface: "eth1",
		TOS:          0x10,
		FwMark:       0x100,
		FwMask:       0xFF0,
		Table:        DefaultTable,
		Action:       RuleActionToTable,
		Flow:         0,
		Comment:      "test rule",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if rule.Priority != 100 {
		t.Errorf("rule priority error: got %d, want %d", rule.Priority, 100)
	}
	if rule.Action != RuleActionToTable {
		t.Errorf("rule action error: got %v, want %v", rule.Action, RuleActionToTable)
	}
	ruleInfo := &RuleInfo{
		RuleConfig:  rule,
		State:       RuleStateActive,
		LastUpdated: time.Now(),
	}
	if ruleInfo.State != RuleStateActive {
		t.Errorf("rule state error: got %v, want %v", ruleInfo.State, RuleStateActive)
	}
}
func TestManagerOptions(t *testing.T) {
	tests := []struct {
		name    string
		options *ManagerOptions
		check   func(*ManagerOptions) error
	}{
		{
			name: "fill default values",
			options: &ManagerOptions{
				LogLevel: "info",
			},
			check: func(opts *ManagerOptions) error {
				if opts.DefaultTable <= 0 {
					return &Error{Code: ErrSystemError, Message: "DefaultTable should be set to default value"}
				}
				if opts.MetricsInterval <= 0 {
					return &Error{Code: ErrSystemError, Message: "MetricsInterval should be set to default value"}
				}
				if opts.EventBufferSize <= 0 {
					return &Error{Code: ErrSystemError, Message: "EventBufferSize should be set to default value"}
				}
				return nil
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager, err := NewRouteManager(tt.options)
			if err != nil {
				t.Fatalf("failed to create manager: %v", err)
			}
			if tt.check != nil {
				if err := tt.check(manager.(*routeManager).options); err != nil {
					t.Errorf("option check failed: %v", err)
				}
			}
		})
	}
}
func TestRouteTypes(t *testing.T) {
	tests := []struct {
		routeType    RouteType
		expectedName string
	}{
		{RouteTypeUnicast, "unicast"},
		{RouteTypeLocal, "local"},
		{RouteTypeBroadcast, "broadcast"},
		{RouteTypeMulticast, "multicast"},
		{RouteTypeBlackhole, "blackhole"},
		{RouteTypeUnreachable, "unreachable"},
		{RouteTypeProhibit, "prohibit"},
		{RouteTypeThrow, "throw"},
	}
	for _, tt := range tests {
		t.Run(tt.expectedName, func(t *testing.T) {
			netlinkType := RouteTypeToNetlink(tt.routeType)
			if netlinkType <= 0 {
				t.Errorf("failed to convert to netlink type")
			}
			convertedType := NetlinkToRouteType(netlinkType)
			if convertedType != tt.routeType {
				t.Errorf("failed to convert from netlink type: got %v, want %v", convertedType, tt.routeType)
			}
		})
	}
}
func TestUtilityFunctions(t *testing.T) {
	tests := []struct {
		name string
		test func(t *testing.T)
	}{
		{
			name: "ParseDestination",
			test: func(t *testing.T) {
				dest, err := ParseDestination("default")
				if err != nil {
					t.Errorf("failed to parse default route: %v", err)
				}
				if dest != nil {
					t.Errorf("default route should return nil")
				}
				dest, err = ParseDestination("192.168.1.0/24")
				if err != nil {
					t.Errorf("failed to parse CIDR: %v", err)
				}
				if dest == nil {
					t.Errorf("CIDR parse result is empty")
				}
				dest, err = ParseDestination("192.168.1.1")
				if err != nil {
					t.Errorf("failed to parse single IP: %v", err)
				}
				if dest == nil {
					t.Errorf("single IP parse result is empty")
				}
				_, err = ParseDestination("invalid")
				if err == nil {
					t.Errorf("should return error for invalid address")
				}
			},
		},
		{
			name: "FormatDestination",
			test: func(t *testing.T) {
				formatted := FormatDestination(nil)
				if formatted != "default" {
					t.Errorf("default route format error: got %s, want default", formatted)
				}
				_, network, _ := net.ParseCIDR("192.168.1.0/24")
				formatted = FormatDestination(network)
				if formatted != "192.168.1.0/24" {
					t.Errorf("network format error: got %s, want 192.168.1.0/24", formatted)
				}
			},
		},
		{
			name: "IsDefaultRoute",
			test: func(t *testing.T) {
				if !IsDefaultRoute(nil) {
					t.Errorf("nil should be recognized as default route")
				}
				_, defaultRoute, _ := net.ParseCIDR("0.0.0.0/0")
				if !IsDefaultRoute(defaultRoute) {
					t.Errorf("0.0.0.0/0 should be recognized as default route")
				}
				_, normalRoute, _ := net.ParseCIDR("192.168.1.0/24")
				if IsDefaultRoute(normalRoute) {
					t.Errorf("192.168.1.0/24 should not be recognized as default route")
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.test)
	}
}
func TestErrorTypes(t *testing.T) {
	tests := []struct {
		name     string
		err      *Error
		expected string
	}{
		{
			name: "simple error",
			err: &Error{
				Code:    ErrRouteNotFound,
				Message: "route not found",
			},
			expected: "route not found",
		},
		{
			name: "error with details",
			err: &Error{
				Code:    ErrInvalidDestination,
				Message: "invalid destination address",
				Details: "address format is incorrect",
			},
			expected: "invalid destination address: address format is incorrect",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Error() != tt.expected {
				t.Errorf("error message mismatch: got %s, want %s", tt.err.Error(), tt.expected)
			}
		})
	}
}
func BenchmarkRouteOperations(b *testing.B) {
	_, dest, err := net.ParseCIDR("192.168.1.0/24")
	if err != nil {
		b.Fatalf("failed to parse destination network: %v", err)
	}
	route := &RouteConfig{
		Destination: dest,
		Gateway:     net.ParseIP("192.168.1.1"),
		Interface:   "eth0",
		Table:       DefaultTable,
		Comment:     "benchmark test route",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if route.Destination == nil {
			b.Fatal("destination address is empty")
		}
		if route.Gateway == nil {
			b.Fatal("gateway address is empty")
		}
	}
}
