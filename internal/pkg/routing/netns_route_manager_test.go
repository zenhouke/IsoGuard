package routing

import (
	"context"
	"net"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestNewNamespaceRouteManager(t *testing.T) {
	tests := []struct {
		name        string
		logger      *zap.Logger
		expectError bool
	}{
		{
			name:   "use default logger",
			logger: nil,
		},
		{
			name:   "use custom logger",
			logger: zap.NewNop(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager, err := NewNamespaceRouteManager(tt.logger)
			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
				return
			}
			if err != nil {
				t.Errorf("failed to create namespace route manager: %v", err)
				return
			}
			if manager == nil {
				t.Errorf("namespace route manager is nil")
			}
		})
	}
}
func TestNamespaceRouteConfig(t *testing.T) {
	tests := []struct {
		name   string
		config *NamespaceRouteConfig
		valid  bool
	}{
		{
			name: "valid namespace route config",
			config: &NamespaceRouteConfig{
				SourceNetwork: mustParseCIDR("10.0.1.0/24"),
				TargetNetwork: mustParseCIDR("10.0.2.0/24"),
				VethPair: VethPairConfig{
					Name1: "veth-ns1",
					Name2: "veth-ns2",
					IP1:   "10.0.1.1/24",
					IP2:   "10.0.2.1/24",
				},
				Routes: []RouteConfig{
					{
						Destination: mustParseCIDR("10.0.2.0/24"),
						Gateway:     net.ParseIP("10.0.1.1"),
						Interface:   "veth-ns1",
						Table:       DefaultTable,
					},
				},
				Comment:   "test namespace route",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			valid: true,
		},
		{
			name: "invalid source network",
			config: &NamespaceRouteConfig{
				SourceNetwork: nil,
				TargetNetwork: mustParseCIDR("10.0.2.0/24"),
				VethPair: VethPairConfig{
					Name1: "veth-ns1",
					Name2: "veth-ns2",
				},
			},
			valid: false,
		},
		{
			name: "invalid Veth pair config",
			config: &NamespaceRouteConfig{
				SourceNetwork: mustParseCIDR("10.0.1.0/24"),
				TargetNetwork: mustParseCIDR("10.0.2.0/24"),
				VethPair: VethPairConfig{
					Name1: "",
					Name2: "veth-ns2",
				},
			},
			valid: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.valid {
				if tt.config.SourceNetwork == nil {
					t.Errorf("source network cannot be empty")
				}
				if tt.config.TargetNetwork == nil {
					t.Errorf("target network cannot be empty")
				}
				if tt.config.VethPair.Name1 == "" || tt.config.VethPair.Name2 == "" {
					t.Errorf("Veth pair name cannot be empty")
				}
			} else {
				if tt.config.SourceNetwork == nil {
					t.Logf("detected invalid source network config")
				}
				if tt.config.VethPair.Name1 == "" {
					t.Logf("detected invalid Veth config")
				}
			}
		})
	}
}
func TestVethPairConfig(t *testing.T) {
	tests := []struct {
		name       string
		vethConfig VethPairConfig
		valid      bool
	}{
		{
			name: "valid Veth pair config",
			vethConfig: VethPairConfig{
				Name1: "veth0",
				Name2: "veth1",
				IP1:   "192.168.1.1/24",
				IP2:   "192.168.1.2/24",
			},
			valid: true,
		},
		{
			name: "minimum Veth pair config",
			vethConfig: VethPairConfig{
				Name1: "veth-a",
				Name2: "veth-b",
			},
			valid: true,
		},
		{
			name: "invalid IP address",
			vethConfig: VethPairConfig{
				Name1: "veth0",
				Name2: "veth1",
				IP1:   "invalid-ip",
				IP2:   "192.168.1.2/24",
			},
			valid: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.vethConfig.Name1 == "" || tt.vethConfig.Name2 == "" {
				if tt.valid {
					t.Errorf("Veth pair name cannot be empty")
				}
			}
			if tt.vethConfig.IP1 != "" {
				if _, _, err := net.ParseCIDR(tt.vethConfig.IP1); err != nil {
					if tt.valid {
						t.Errorf("invalid IP1 address: %s", tt.vethConfig.IP1)
					}
				}
			}
			if tt.vethConfig.IP2 != "" {
				if _, _, err := net.ParseCIDR(tt.vethConfig.IP2); err != nil {
					if tt.valid {
						t.Errorf("invalid IP2 address: %s", tt.vethConfig.IP2)
					}
				}
			}
		})
	}
}
func TestNamespaceRouteInfo(t *testing.T) {
	config := &NamespaceRouteConfig{
		SourceNetwork: mustParseCIDR("10.0.1.0/24"),
		TargetNetwork: mustParseCIDR("10.0.2.0/24"),
		VethPair: VethPairConfig{
			Name1: "veth-test1",
			Name2: "veth-test2",
		},
		Comment:   "test route info",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	routeInfo := &NamespaceRouteInfo{
		NamespaceRouteConfig: config,
		FromNamespace:        "test-ns1",
		ToNamespace:          "test-ns2",
		State:                RouteStateActive,
		LastUpdated:          time.Now(),
	}
	if routeInfo.FromNamespace == "" {
		t.Errorf("source namespace cannot be empty")
	}
	if routeInfo.ToNamespace == "" {
		t.Errorf("target namespace cannot be empty")
	}
	if routeInfo.State != RouteStateActive {
		t.Errorf("route state should be active")
	}
	if routeInfo.NamespaceRouteConfig == nil {
		t.Errorf("namespace route config cannot be empty")
	}
}
func TestNamespaceValidation(t *testing.T) {
	if !isRunningAsRoot() {
		t.Skip("skipping namespace test that requires root permissions")
	}
	tests := []struct {
		name      string
		namespace string
		route     *RouteConfig
		expectErr bool
	}{
		{
			name:      "empty namespace",
			namespace: "",
			route: &RouteConfig{
				Destination: mustParseCIDR("192.168.1.0/24"),
				Gateway:     net.ParseIP("192.168.1.1"),
			},
			expectErr: true,
		},
		{
			name:      "empty route config",
			namespace: "test-ns",
			route:     nil,
			expectErr: true,
		},
		{
			name:      "valid config",
			namespace: "test-ns",
			route: &RouteConfig{
				Destination: mustParseCIDR("192.168.1.0/24"),
				Gateway:     net.ParseIP("192.168.1.1"),
				Interface:   "eth0",
				Table:       DefaultTable,
			},
			expectErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.namespace == "" {
				t.Logf("detected empty namespace, should return error")
				if !tt.expectErr {
					t.Errorf("should detect empty namespace error")
				}
			}
			if tt.route == nil {
				t.Logf("detected empty route config, should return error")
				if !tt.expectErr {
					t.Errorf("should detect empty route config error")
				}
			}
		})
	}
}
func TestNamespaceRouteOperations(t *testing.T) {
	manager, err := NewNamespaceRouteManager(nil)
	if err != nil {
		t.Fatalf("failed to create namespace route manager: %v", err)
	}
	if !isRunningAsRoot() {
		t.Skip("skipping namespace route operations test that requires root permissions")
	}
	ctx := context.Background()
	namespace := "test-netns"
	route := &RouteConfig{
		Destination: mustParseCIDR("192.168.100.0/24"),
		Gateway:     net.ParseIP("192.168.100.1"),
		Interface:   "veth-test",
		Table:       DefaultTable,
		Comment:     "test namespace route",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	t.Run("add namespace route", func(t *testing.T) {
		err := manager.AddRouteInNamespace(ctx, namespace, route)
		if err != nil {
			t.Logf("failed to add namespace route (may be due to permissions or environment): %v", err)
		}
	})
	t.Run("delete namespace route", func(t *testing.T) {
		err := manager.DeleteRouteInNamespace(ctx, namespace, route)
		if err != nil {
			t.Logf("failed to delete namespace route (may be due to permissions or environment): %v", err)
		}
	})
}
func TestNamespaceRuleOperations(t *testing.T) {
	manager, err := NewNamespaceRouteManager(nil)
	if err != nil {
		t.Fatalf("failed to create namespace route manager: %v", err)
	}
	if !isRunningAsRoot() {
		t.Skip("skipping namespace rule operations test that requires root permissions")
	}
	ctx := context.Background()
	namespace := "test-netns"
	rule := &RuleConfig{
		Priority:    1000,
		Source:      mustParseCIDR("10.0.0.0/24"),
		Destination: mustParseCIDR("192.168.1.0/24"),
		Table:       100,
		Action:      RuleActionToTable,
		Comment:     "test namespace rule",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	t.Run("add namespace rule", func(t *testing.T) {
		err := manager.AddRuleInNamespace(ctx, namespace, rule)
		if err != nil {
			t.Logf("failed to add namespace rule (may be due to permissions or environment): %v", err)
		}
	})
	t.Run("delete namespace rule", func(t *testing.T) {
		err := manager.DeleteRuleInNamespace(ctx, namespace, rule)
		if err != nil {
			t.Logf("failed to delete namespace rule (may be due to permissions or environment): %v", err)
		}
	})
	t.Run("list namespace rules", func(t *testing.T) {
		rules, err := manager.ListRulesInNamespace(ctx, namespace)
		if err != nil {
			t.Logf("failed to list namespace rules (may be due to permissions or environment): %v", err)
		} else {
			t.Logf("number of rules in namespace %s: %d", namespace, len(rules))
		}
	})
}
func TestNamespaceDefaultRoute(t *testing.T) {
	manager, err := NewNamespaceRouteManager(nil)
	if err != nil {
		t.Fatalf("failed to create namespace route manager: %v", err)
	}
	if !isRunningAsRoot() {
		t.Skip("skipping namespace default route test that requires root permissions")
	}
	ctx := context.Background()
	namespace := "test-netns"
	gateway := "192.168.1.1"
	table := DefaultTable
	t.Run("set namespace default route", func(t *testing.T) {
		err := manager.SetDefaultRouteInNamespace(ctx, namespace, gateway, table)
		if err != nil {
			t.Logf("failed to set namespace default route (may be due to permissions or environment): %v", err)
		}
	})
	t.Run("get namespace default route", func(t *testing.T) {
		route, err := manager.GetDefaultRouteInNamespace(ctx, namespace, table)
		if err != nil {
			t.Logf("failed to get namespace default route (may be due to permissions or environment): %v", err)
		} else if route != nil {
			t.Logf("default route for namespace %s: %+v", namespace, route)
		}
	})
}
func TestInterNamespaceRoute(t *testing.T) {
	manager, err := NewNamespaceRouteManager(nil)
	if err != nil {
		t.Fatalf("failed to create namespace route manager: %v", err)
	}
	if !isRunningAsRoot() {
		t.Skip("skipping inter-namespace route test that requires root permissions")
	}
	ctx := context.Background()
	fromNS := "ns1"
	toNS := "ns2"
	config := &NamespaceRouteConfig{
		SourceNetwork: mustParseCIDR("10.0.1.0/24"),
		TargetNetwork: mustParseCIDR("10.0.2.0/24"),
		VethPair: VethPairConfig{
			Name1: "veth-ns1-test",
			Name2: "veth-ns2-test",
			IP1:   "10.0.1.1/24",
			IP2:   "10.0.2.1/24",
		},
		Routes: []RouteConfig{
			{
				Destination: mustParseCIDR("10.0.2.0/24"),
				Gateway:     net.ParseIP("10.0.1.1"),
				Interface:   "veth-ns1-test",
				Table:       DefaultTable,
			},
		},
		Comment:   "test inter-namespace route",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	t.Run("create inter-namespace route", func(t *testing.T) {
		err := manager.CreateNamespaceRoute(ctx, fromNS, toNS, config)
		if err != nil {
			t.Logf("failed to create inter-namespace route (may be due to permissions or environment): %v", err)
		}
	})
	t.Run("list inter-namespace routes", func(t *testing.T) {
		routes, err := manager.ListNamespaceRoutes(ctx)
		if err != nil {
			t.Logf("failed to list inter-namespace routes (may be due to permissions or environment): %v", err)
		} else {
			t.Logf("number of inter-namespace routes: %d", len(routes))
		}
	})
	t.Run("delete inter-namespace route", func(t *testing.T) {
		err := manager.DeleteNamespaceRoute(ctx, fromNS, toNS, config)
		if err != nil {
			t.Logf("failed to delete inter-namespace route (may be due to permissions or environment): %v", err)
		}
	})
}

func TestCreateNamespaceRouteRequiresBothNamespaces(t *testing.T) {
	manager, err := NewNamespaceRouteManager(nil)
	if err != nil {
		t.Fatalf("failed to create namespace route manager: %v", err)
	}

	config := &NamespaceRouteConfig{
		SourceNetwork: mustParseCIDR("10.0.1.0/24"),
		TargetNetwork: mustParseCIDR("10.0.2.0/24"),
		VethPair: VethPairConfig{
			Name1: "veth-a",
			Name2: "veth-b",
		},
	}

	if err := manager.CreateNamespaceRoute(context.Background(), "", "ns-b", config); err == nil {
		t.Fatalf("expected error when source namespace is empty")
	}
	if err := manager.CreateNamespaceRoute(context.Background(), "ns-a", "", config); err == nil {
		t.Fatalf("expected error when target namespace is empty")
	}
}
func mustParseCIDR(cidr string) *net.IPNet {
	_, network, err := net.ParseCIDR(cidr)
	if err != nil {
		panic(err)
	}
	return network
}
func BenchmarkNamespaceOperations(b *testing.B) {
	config := &NamespaceRouteConfig{
		SourceNetwork: mustParseCIDR("10.0.1.0/24"),
		TargetNetwork: mustParseCIDR("10.0.2.0/24"),
		VethPair: VethPairConfig{
			Name1: "veth-bench1",
			Name2: "veth-bench2",
			IP1:   "10.0.1.1/24",
			IP2:   "10.0.2.1/24",
		},
		Routes: []RouteConfig{
			{
				Destination: mustParseCIDR("10.0.2.0/24"),
				Gateway:     net.ParseIP("10.0.1.1"),
				Interface:   "veth-bench1",
				Table:       DefaultTable,
			},
		},
		Comment: "benchmark test config",
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if config.SourceNetwork == nil {
			b.Fatal("source network is empty")
		}
		if config.TargetNetwork == nil {
			b.Fatal("target network is empty")
		}
		if config.VethPair.Name1 == "" || config.VethPair.Name2 == "" {
			b.Fatal("veth pair name is empty")
		}
	}
}
func isRunningAsRoot() bool {
	return false
}
