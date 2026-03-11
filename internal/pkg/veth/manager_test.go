//go:build linux

package veth

import (
	"context"
	"testing"
	"time"
)

func TestManagerOptions(t *testing.T) {
	t.Run("default options", func(t *testing.T) {
		opts := DefaultManagerOptions()

		if opts.LogLevel != "info" {
			t.Errorf("Expected LogLevel 'info', got %s", opts.LogLevel)
		}

		if !opts.MetricsEnabled {
			t.Error("Expected MetricsEnabled to be true")
		}

		if opts.MetricsInterval != 30*time.Second {
			t.Errorf("Expected MetricsInterval 30s, got %v", opts.MetricsInterval)
		}

		if !opts.AutoCleanup {
			t.Error("Expected AutoCleanup to be true")
		}
	})
}

func TestNewVethManager(t *testing.T) {
	t.Run("create with default options", func(t *testing.T) {
		manager, err := NewVethManager(nil)
		if err != nil {
			t.Fatalf("Failed to create manager: %v", err)
		}

		if manager == nil {
			t.Fatal("Manager is nil")
		}
	})

	t.Run("create with custom options", func(t *testing.T) {
		opts := &ManagerOptions{
			LogLevel:            "debug",
			MetricsEnabled:      false,
			MetricsInterval:     10 * time.Second,
			EventsEnabled:       false,
			AutoCleanup:         false,
			CleanupInterval:     1 * time.Minute,
			OrphanDetectionTime: 5 * time.Minute,
		}

		manager, err := NewVethManager(opts)
		if err != nil {
			t.Fatalf("Failed to create manager: %v", err)
		}

		if manager == nil {
			t.Fatal("Manager is nil")
		}
	})
}

func TestVethPairConfigValidation(t *testing.T) {
	manager, err := NewVethManager(DefaultManagerOptions())
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	vm := manager.(*vethManager)

	tests := []struct {
		name      string
		config    *VethPairConfig
		expectErr bool
		errMsg    string
	}{
		{
			name: "valid config",
			config: &VethPairConfig{
				Name1: "veth0",
				Name2: "veth1",
				MTU:   1500,
			},
			expectErr: false,
		},
		{
			name: "empty name1",
			config: &VethPairConfig{
				Name1: "",
				Name2: "veth1",
				MTU:   1500,
			},
			expectErr: true,
			errMsg:    "both veth names must be specified",
		},
		{
			name: "empty name2",
			config: &VethPairConfig{
				Name1: "veth0",
				Name2: "",
				MTU:   1500,
			},
			expectErr: true,
			errMsg:    "both veth names must be specified",
		},
		{
			name: "same names",
			config: &VethPairConfig{
				Name1: "veth0",
				Name2: "veth0",
				MTU:   1500,
			},
			expectErr: true,
			errMsg:    "veth names must be different",
		},
		{
			name: "name too long",
			config: &VethPairConfig{
				Name1: "veth-very-long-name-that-exceeds-limit",
				Name2: "veth1",
				MTU:   1500,
			},
			expectErr: true,
			errMsg:    "interface names must be 15 characters or less",
		},
		{
			name: "MTU too small",
			config: &VethPairConfig{
				Name1: "veth0",
				Name2: "veth1",
				MTU:   67,
			},
			expectErr: true,
			errMsg:    "MTU too small",
		},
		{
			name: "MTU too large",
			config: &VethPairConfig{
				Name1: "veth0",
				Name2: "veth1",
				MTU:   65537,
			},
			expectErr: true,
			errMsg:    "MTU too large",
		},
		{
			name: "zero MTU (should use default)",
			config: &VethPairConfig{
				Name1: "veth0",
				Name2: "veth1",
				MTU:   0,
			},
			expectErr: false,
		},
		{
			name: "invalid IP address in interface config",
			config: &VethPairConfig{
				Name1: "veth0",
				Name2: "veth1",
				MTU:   1500,
				Interface1: &VethInterfaceConfig{
					IPAddresses: []string{"invalid-ip"},
				},
			},
			expectErr: true,
			errMsg:    "invalid IP address",
		},
		{
			name: "invalid MAC address",
			config: &VethPairConfig{
				Name1: "veth0",
				Name2: "veth1",
				MTU:   1500,
				Interface1: &VethInterfaceConfig{
					MAC: "invalid-mac",
				},
			},
			expectErr: true,
			errMsg:    "invalid MAC address",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := vm.validateVethPairConfig(tt.config)

			if tt.expectErr {
				if err == nil {
					t.Error("Expected error but got none")
				} else if tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("Expected error message to contain '%s', got '%s'", tt.errMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				// 检查默认MTU是否被设置
				if tt.config.MTU == 0 && tt.config.MTU != 1500 {
					t.Error("Expected default MTU to be set to 1500")
				}
			}
		})
	}
}

func TestNamespaceVethConfigValidation(t *testing.T) {
	manager, err := NewVethManager(DefaultManagerOptions())
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	vm := manager.(*vethManager)

	tests := []struct {
		name      string
		config    *NamespaceVethConfig
		expectErr bool
		errMsg    string
	}{
		{
			name: "valid config",
			config: &NamespaceVethConfig{
				PairName:       "test-pair",
				Namespace1:     "",
				Namespace2:     "test-ns",
				InterfaceName1: "veth-host",
				InterfaceName2: "veth-ns",
				MTU:            1500,
			},
			expectErr: false,
		},
		{
			name: "empty pair name",
			config: &NamespaceVethConfig{
				PairName:       "",
				Namespace1:     "",
				Namespace2:     "test-ns",
				InterfaceName1: "veth-host",
				InterfaceName2: "veth-ns",
			},
			expectErr: true,
			errMsg:    "pair name must be specified",
		},
		{
			name: "empty interface names",
			config: &NamespaceVethConfig{
				PairName:       "test-pair",
				Namespace1:     "",
				Namespace2:     "test-ns",
				InterfaceName1: "",
				InterfaceName2: "veth-ns",
			},
			expectErr: true,
			errMsg:    "both interface names must be specified",
		},
		{
			name: "same interface names",
			config: &NamespaceVethConfig{
				PairName:       "test-pair",
				Namespace1:     "",
				Namespace2:     "test-ns",
				InterfaceName1: "veth-same",
				InterfaceName2: "veth-same",
			},
			expectErr: true,
			errMsg:    "interface names must be different",
		},
		{
			name: "interface name too long",
			config: &NamespaceVethConfig{
				PairName:       "test-pair",
				Namespace1:     "",
				Namespace2:     "test-ns",
				InterfaceName1: "veth-very-long-name-exceeds-limit",
				InterfaceName2: "veth-ns",
			},
			expectErr: true,
			errMsg:    "interface names must be 15 characters or less",
		},
		{
			name: "namespace name too long",
			config: &NamespaceVethConfig{
				PairName:       "test-pair",
				Namespace1:     "",
				Namespace2:     string(make([]byte, 256)), // 256 characters
				InterfaceName1: "veth-host",
				InterfaceName2: "veth-ns",
			},
			expectErr: true,
			errMsg:    "namespace2 name too long",
		},
		{
			name: "invalid IP address in network config",
			config: &NamespaceVethConfig{
				PairName:       "test-pair",
				Namespace1:     "",
				Namespace2:     "test-ns",
				InterfaceName1: "veth-host",
				InterfaceName2: "veth-ns",
				Network1: &NamespaceNetworkConfig{
					IPAddress: "invalid-ip",
				},
			},
			expectErr: true,
			errMsg:    "invalid IP address in network1",
		},
		{
			name: "invalid gateway address",
			config: &NamespaceVethConfig{
				PairName:       "test-pair",
				Namespace1:     "",
				Namespace2:     "test-ns",
				InterfaceName1: "veth-host",
				InterfaceName2: "veth-ns",
				Network1: &NamespaceNetworkConfig{
					Gateway: "invalid-gateway",
				},
			},
			expectErr: true,
			errMsg:    "invalid gateway address in network1",
		},
		{
			name: "invalid DNS address",
			config: &NamespaceVethConfig{
				PairName:       "test-pair",
				Namespace1:     "",
				Namespace2:     "test-ns",
				InterfaceName1: "veth-host",
				InterfaceName2: "veth-ns",
				Network1: &NamespaceNetworkConfig{
					DNS: []string{"8.8.8.8", "invalid-dns"},
				},
			},
			expectErr: true,
			errMsg:    "invalid DNS address 2 in network1",
		},
		{
			name: "invalid route format",
			config: &NamespaceVethConfig{
				PairName:       "test-pair",
				Namespace1:     "",
				Namespace2:     "test-ns",
				InterfaceName1: "veth-host",
				InterfaceName2: "veth-ns",
				Network1: &NamespaceNetworkConfig{
					Routes: []string{"invalid-route-format"},
				},
			},
			expectErr: true,
			errMsg:    "invalid route format 1 in network1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := vm.validateNamespaceVethConfig(tt.config)

			if tt.expectErr {
				if err == nil {
					t.Error("Expected error but got none")
				} else if tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("Expected error message to contain '%s', got '%s'", tt.errMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
			}
		})
	}
}

func TestManagerLifecycle(t *testing.T) {
	manager, err := NewVethManager(DefaultManagerOptions())
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	ctx := context.Background()

	// Test start
	if err := manager.Start(ctx); err != nil {
		t.Fatalf("Failed to start manager: %v", err)
	}

	// Test double start (should fail)
	if err := manager.Start(ctx); err == nil {
		t.Error("Expected error when starting already running manager")
	}

	// Test stop
	if err := manager.Stop(ctx); err != nil {
		t.Errorf("Failed to stop manager: %v", err)
	}

	// Test cleanup
	if err := manager.Cleanup(ctx); err != nil {
		t.Errorf("Failed to cleanup manager: %v", err)
	}
}

func TestVethStatus(t *testing.T) {
	tests := []struct {
		status VethStatus
		str    string
	}{
		{VethStatusUnknown, "UNKNOWN"},
		{VethStatusDown, "DOWN"},
		{VethStatusUp, "UP"},
		{VethStatusError, "ERROR"},
	}

	for _, tt := range tests {
		t.Run(tt.str, func(t *testing.T) {
			if tt.status.String() != tt.str {
				t.Errorf("Expected %s, got %s", tt.str, tt.status.String())
			}
		})
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) > 0 && findSubstring(s, substr) >= 0)
}

func findSubstring(s, substr string) int {
	if len(substr) == 0 {
		return 0
	}
	if len(substr) > len(s) {
		return -1
	}
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
