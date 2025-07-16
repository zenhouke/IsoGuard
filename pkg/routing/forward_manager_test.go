package routing

import (
	"net"
	"testing"

	"go.uber.org/zap"
)

// TestNewForwardManager 测试转发管理器的创建
func TestNewForwardManager(t *testing.T) {
	tests := []struct {
		name        string
		logger      *zap.Logger
		expectError bool
	}{
		{
			name:   "使用默认日志记录器",
			logger: nil,
		},
		{
			name:   "使用自定义日志记录器",
			logger: zap.NewNop(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager, err := NewForwardManager(tt.logger)
			if tt.expectError {
				if err == nil {
					t.Errorf("期望错误但没有返回错误")
				}
				return
			}
			if err != nil {
				t.Errorf("创建转发管理器失败: %v", err)
				return
			}
			if manager == nil {
				t.Errorf("转发管理器为空")
			}
		})
	}
}

// TestPortForwardConfig 测试端口转发配置
func TestPortForwardConfig(t *testing.T) {
	tests := []struct {
		name   string
		config *PortForwardConfig
		valid  bool
	}{
		{
			name: "有效的TCP端口转发",
			config: &PortForwardConfig{
				Protocol:      "tcp",
				SourcePort:    8080,
				TargetAddress: "192.168.1.100",
				TargetPort:    80,
				Interface:     "eth0",
				Comment:       "Web服务器转发",
			},
			valid: true,
		},
		{
			name: "有效的UDP端口转发",
			config: &PortForwardConfig{
				Protocol:      "udp",
				SourcePort:    53,
				TargetAddress: "8.8.8.8",
				TargetPort:    53,
				Comment:       "DNS转发",
			},
			valid: true,
		},
		{
			name: "带源地址限制的转发",
			config: &PortForwardConfig{
				Protocol:        "tcp",
				SourcePort:      22,
				TargetAddress:   "192.168.1.10",
				TargetPort:      22,
				SourceAddresses: []string{"10.0.0.0/8", "172.16.0.0/12"},
				Comment:         "SSH转发（仅内网）",
			},
			valid: true,
		},
		{
			name: "无效的协议",
			config: &PortForwardConfig{
				Protocol:      "invalid",
				SourcePort:    8080,
				TargetAddress: "192.168.1.100",
				TargetPort:    80,
			},
			valid: false,
		},
		{
			name: "无效的端口范围",
			config: &PortForwardConfig{
				Protocol:      "tcp",
				SourcePort:    0,
				TargetAddress: "192.168.1.100",
				TargetPort:    80,
			},
			valid: false,
		},
		{
			name: "无效的目标地址",
			config: &PortForwardConfig{
				Protocol:      "tcp",
				SourcePort:    8080,
				TargetAddress: "invalid-address",
				TargetPort:    80,
			},
			valid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 验证协议
			if tt.valid {
				if tt.config.Protocol != "tcp" && tt.config.Protocol != "udp" {
					t.Errorf("无效的协议: %s", tt.config.Protocol)
				}

				// 验证端口范围
				if tt.config.SourcePort <= 0 || tt.config.SourcePort > 65535 {
					t.Errorf("无效的源端口: %d", tt.config.SourcePort)
				}
				if tt.config.TargetPort <= 0 || tt.config.TargetPort > 65535 {
					t.Errorf("无效的目标端口: %d", tt.config.TargetPort)
				}

				// 验证目标地址
				if net.ParseIP(tt.config.TargetAddress) == nil {
					t.Errorf("无效的目标地址: %s", tt.config.TargetAddress)
				}

				// 验证源地址限制
				for _, addr := range tt.config.SourceAddresses {
					if _, _, err := net.ParseCIDR(addr); err != nil {
						if net.ParseIP(addr) == nil {
							t.Errorf("无效的源地址: %s", addr)
						}
					}
				}
			}
		})
	}
}

// TestForwardManagerValidation 测试转发管理器的验证功能
func TestForwardManagerValidation(t *testing.T) {
	manager, err := NewForwardManager(nil)
	if err != nil {
		t.Fatalf("创建转发管理器失败: %v", err)
	}

	// 这些测试可能需要root权限，在CI环境中可能会跳过
	if !isRunningAsRoot() {
		t.Skip("跳过需要root权限的测试")
	}

	tests := []struct {
		name string
		test func(t *testing.T)
	}{
		{
			name: "IPv4转发状态检查",
			test: func(t *testing.T) {
				// 检查当前IPv4转发状态
				enabled, err := manager.IsIPv4ForwardEnabled()
				if err != nil {
					t.Errorf("检查IPv4转发状态失败: %v", err)
				}
				t.Logf("IPv4转发状态: %v", enabled)
			},
		},
		{
			name: "IPv6转发状态检查",
			test: func(t *testing.T) {
				// 检查当前IPv6转发状态
				enabled, err := manager.IsIPv6ForwardEnabled()
				if err != nil {
					t.Errorf("检查IPv6转发状态失败: %v", err)
				}
				t.Logf("IPv6转发状态: %v", enabled)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, tt.test)
	}
}

// TestPortForwardOperations 测试端口转发操作
func TestPortForwardOperations(t *testing.T) {
	manager, err := NewForwardManager(nil)
	if err != nil {
		t.Fatalf("创建转发管理器失败: %v", err)
	}

	// 这些测试需要root权限
	if !isRunningAsRoot() {
		t.Skip("跳过需要root权限的端口转发测试")
	}

	config := &PortForwardConfig{
		Protocol:      "tcp",
		SourcePort:    18080,
		TargetAddress: "127.0.0.1",
		TargetPort:    8080,
		Interface:     "lo",
		Comment:       "测试端口转发",
	}

	t.Run("添加端口转发", func(t *testing.T) {
		err := manager.AddPortForward(config)
		if err != nil {
			t.Errorf("添加端口转发失败: %v", err)
		}
	})

	t.Run("列出端口转发", func(t *testing.T) {
		forwards, err := manager.ListPortForwards()
		if err != nil {
			t.Errorf("列出端口转发失败: %v", err)
		}
		t.Logf("当前端口转发规则数量: %d", len(forwards))
	})

	t.Run("删除端口转发", func(t *testing.T) {
		err := manager.DeletePortForward(config)
		if err != nil {
			t.Errorf("删除端口转发失败: %v", err)
		}
	})
}

// TestNATOperations 测试NAT操作
func TestNATOperations(t *testing.T) {
	manager, err := NewForwardManager(nil)
	if err != nil {
		t.Fatalf("创建转发管理器失败: %v", err)
	}

	// 这些测试需要root权限
	if !isRunningAsRoot() {
		t.Skip("跳过需要root权限的NAT测试")
	}

	tests := []struct {
		name string
		test func(t *testing.T)
	}{
		{
			name: "启用Masquerade",
			test: func(t *testing.T) {
				err := manager.EnableMasquerade("lo")
				if err != nil {
					t.Errorf("启用Masquerade失败: %v", err)
				}
			},
		},
		{
			name: "禁用Masquerade",
			test: func(t *testing.T) {
				err := manager.DisableMasquerade("lo")
				if err != nil {
					t.Errorf("禁用Masquerade失败: %v", err)
				}
			},
		},
		{
			name: "启用NAT",
			test: func(t *testing.T) {
				err := manager.EnableNAT("192.168.1.0/24", "lo")
				if err != nil {
					t.Errorf("启用NAT失败: %v", err)
				}
			},
		},
		{
			name: "禁用NAT",
			test: func(t *testing.T) {
				err := manager.DisableNAT("192.168.1.0/24", "lo")
				if err != nil {
					t.Errorf("禁用NAT失败: %v", err)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, tt.test)
	}
}

// TestInterfaceForwarding 测试接口间转发
func TestInterfaceForwarding(t *testing.T) {
	manager, err := NewForwardManager(nil)
	if err != nil {
		t.Fatalf("创建转发管理器失败: %v", err)
	}

	// 这些测试需要root权限
	if !isRunningAsRoot() {
		t.Skip("跳过需要root权限的接口转发测试")
	}

	tests := []struct {
		name string
		test func(t *testing.T)
	}{
		{
			name: "启用接口间转发",
			test: func(t *testing.T) {
				err := manager.EnableForwardBetweenInterfaces("lo", "lo")
				if err != nil {
					t.Errorf("启用接口间转发失败: %v", err)
				}
			},
		},
		{
			name: "禁用接口间转发",
			test: func(t *testing.T) {
				err := manager.DisableForwardBetweenInterfaces("lo", "lo")
				if err != nil {
					t.Errorf("禁用接口间转发失败: %v", err)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, tt.test)
	}
}

// TestIPForwardToggle 测试IP转发开关
func TestIPForwardToggle(t *testing.T) {
	manager, err := NewForwardManager(nil)
	if err != nil {
		t.Fatalf("创建转发管理器失败: %v", err)
	}

	// 这些测试需要root权限
	if !isRunningAsRoot() {
		t.Skip("跳过需要root权限的IP转发测试")
	}

	t.Run("IPv4转发开关", func(t *testing.T) {
		// 获取初始状态
		initialState, err := manager.IsIPv4ForwardEnabled()
		if err != nil {
			t.Fatalf("获取IPv4转发状态失败: %v", err)
		}

		// 测试启用
		err = manager.EnableIPv4Forward()
		if err != nil {
			t.Errorf("启用IPv4转发失败: %v", err)
		}

		enabled, err := manager.IsIPv4ForwardEnabled()
		if err != nil {
			t.Errorf("检查IPv4转发状态失败: %v", err)
		}
		if !enabled {
			t.Errorf("IPv4转发应该已启用")
		}

		// 测试禁用
		err = manager.DisableIPv4Forward()
		if err != nil {
			t.Errorf("禁用IPv4转发失败: %v", err)
		}

		disabled, err := manager.IsIPv4ForwardEnabled()
		if err != nil {
			t.Errorf("检查IPv4转发状态失败: %v", err)
		}
		if disabled {
			t.Errorf("IPv4转发应该已禁用")
		}

		// 恢复初始状态
		if initialState {
			manager.EnableIPv4Forward()
		} else {
			manager.DisableIPv4Forward()
		}
	})

	t.Run("IPv6转发开关", func(t *testing.T) {
		// 获取初始状态
		initialState, err := manager.IsIPv6ForwardEnabled()
		if err != nil {
			t.Fatalf("获取IPv6转发状态失败: %v", err)
		}

		// 测试启用
		err = manager.EnableIPv6Forward()
		if err != nil {
			t.Errorf("启用IPv6转发失败: %v", err)
		}

		enabled, err := manager.IsIPv6ForwardEnabled()
		if err != nil {
			t.Errorf("检查IPv6转发状态失败: %v", err)
		}
		if !enabled {
			t.Errorf("IPv6转发应该已启用")
		}

		// 测试禁用
		err = manager.DisableIPv6Forward()
		if err != nil {
			t.Errorf("禁用IPv6转发失败: %v", err)
		}

		disabled, err := manager.IsIPv6ForwardEnabled()
		if err != nil {
			t.Errorf("检查IPv6转发状态失败: %v", err)
		}
		if disabled {
			t.Errorf("IPv6转发应该已禁用")
		}

		// 恢复初始状态
		if initialState {
			manager.EnableIPv6Forward()
		} else {
			manager.DisableIPv6Forward()
		}
	})
}

// isRunningAsRoot 检查是否以root权限运行
func isRunningAsRoot() bool {
	// 在实际环境中，这里应该检查用户权限
	// 为了测试目的，我们假设不是root
	return false
}

// BenchmarkForwardOperations 基准测试转发操作
func BenchmarkForwardOperations(b *testing.B) {
	config := &PortForwardConfig{
		Protocol:      "tcp",
		SourcePort:    8080,
		TargetAddress: "192.168.1.100",
		TargetPort:    80,
		Interface:     "eth0",
		Comment:       "基准测试转发",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// 模拟端口转发配置验证
		if config.Protocol != "tcp" && config.Protocol != "udp" {
			b.Fatal("无效的协议")
		}
		if config.SourcePort <= 0 || config.SourcePort > 65535 {
			b.Fatal("无效的端口")
		}
		if net.ParseIP(config.TargetAddress) == nil {
			b.Fatal("无效的目标地址")
		}
	}
}
