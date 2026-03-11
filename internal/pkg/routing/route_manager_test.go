//go:build linux

package routing

import (
	"net"
	"testing"
	"time"
)

// TestNewRouteManager 测试路由管理器的创建
func TestNewRouteManager(t *testing.T) {
	tests := []struct {
		name        string
		options     *ManagerOptions
		expectError bool
	}{
		{
			name:    "默认选项",
			options: nil,
		},
		{
			name: "自定义选项",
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
			name: "无效的表ID",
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
					t.Errorf("期望错误但没有返回错误")
				}
				return
			}
			if err != nil {
				t.Errorf("创建路由管理器失败: %v", err)
				return
			}
			if manager == nil {
				t.Errorf("管理器为空")
				return
			}

			// 验证子管理器存在
			if manager.GetForwardManager() == nil {
				t.Errorf("转发管理器为空")
			}
			if manager.GetNamespaceManager() == nil {
				t.Errorf("命名空间管理器为空")
			}
		})
	}
}

// TestRouteConfig 测试路由配置
func TestRouteConfig(t *testing.T) {

	// 测试路由配置
	_, dest, err := net.ParseCIDR("192.168.1.0/24")
	if err != nil {
		t.Fatalf("解析目标网络失败: %v", err)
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
		Comment:     "测试路由",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// 测试路由的字符串表示
	if route.Comment == "" {
		t.Errorf("路由注释为空")
	}

	// 测试路由信息
	routeInfo := &RouteInfo{
		RouteConfig: route,
		State:       RouteStateActive,
		Flags:       RouteFlags(0),
		UseCount:    0,
		LastUpdated: time.Now(),
	}

	if routeInfo.State != RouteStateActive {
		t.Errorf("路由状态错误: got %v, want %v", routeInfo.State, RouteStateActive)
	}
}

// TestRuleConfig 测试规则配置
func TestRuleConfig(t *testing.T) {
	// 测试规则配置
	_, src, err := net.ParseCIDR("10.0.0.0/24")
	if err != nil {
		t.Fatalf("解析源网络失败: %v", err)
	}

	_, dest, err := net.ParseCIDR("192.168.1.0/24")
	if err != nil {
		t.Fatalf("解析目标网络失败: %v", err)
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
		Comment:      "测试规则",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// 测试规则的基本属性
	if rule.Priority != 100 {
		t.Errorf("规则优先级错误: got %d, want %d", rule.Priority, 100)
	}

	if rule.Action != RuleActionToTable {
		t.Errorf("规则动作错误: got %v, want %v", rule.Action, RuleActionToTable)
	}

	// 测试规则信息
	ruleInfo := &RuleInfo{
		RuleConfig:  rule,
		State:       RuleStateActive,
		LastUpdated: time.Now(),
	}

	if ruleInfo.State != RuleStateActive {
		t.Errorf("规则状态错误: got %v, want %v", ruleInfo.State, RuleStateActive)
	}
}

// TestManagerOptions 测试管理器选项
func TestManagerOptions(t *testing.T) {
	tests := []struct {
		name    string
		options *ManagerOptions
		check   func(*ManagerOptions) error
	}{
		{
			name: "默认值填充",
			options: &ManagerOptions{
				LogLevel: "info",
			},
			check: func(opts *ManagerOptions) error {
				if opts.DefaultTable <= 0 {
					return &Error{Code: ErrSystemError, Message: "DefaultTable 应该被设置为默认值"}
				}
				if opts.MetricsInterval <= 0 {
					return &Error{Code: ErrSystemError, Message: "MetricsInterval 应该被设置为默认值"}
				}
				if opts.EventBufferSize <= 0 {
					return &Error{Code: ErrSystemError, Message: "EventBufferSize 应该被设置为默认值"}
				}
				return nil
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager, err := NewRouteManager(tt.options)
			if err != nil {
				t.Fatalf("创建管理器失败: %v", err)
			}

			// 检查选项
			if tt.check != nil {
				if err := tt.check(manager.(*routeManager).options); err != nil {
					t.Errorf("选项检查失败: %v", err)
				}
			}
		})
	}
}

// TestRouteTypes 测试路由类型
func TestRouteTypes(t *testing.T) {
	tests := []struct {
		routeType    RouteType
		expectedName string
	}{
		{RouteTypeUnicast, "单播"},
		{RouteTypeLocal, "本地"},
		{RouteTypeBroadcast, "广播"},
		{RouteTypeMulticast, "多播"},
		{RouteTypeBlackhole, "黑洞"},
		{RouteTypeUnreachable, "不可达"},
		{RouteTypeProhibit, "禁止"},
		{RouteTypeThrow, "抛出"},
	}

	for _, tt := range tests {
		t.Run(tt.expectedName, func(t *testing.T) {
			// 测试到netlink类型的转换
			netlinkType := RouteTypeToNetlink(tt.routeType)
			if netlinkType <= 0 {
				t.Errorf("转换到netlink类型失败")
			}

			// 测试从netlink类型的转换
			convertedType := NetlinkToRouteType(netlinkType)
			if convertedType != tt.routeType {
				t.Errorf("从netlink类型转换失败: got %v, want %v", convertedType, tt.routeType)
			}
		})
	}
}

// TestUtilityFunctions 测试工具函数
func TestUtilityFunctions(t *testing.T) {
	tests := []struct {
		name string
		test func(t *testing.T)
	}{
		{
			name: "ParseDestination",
			test: func(t *testing.T) {
				// 测试默认路由
				dest, err := ParseDestination("default")
				if err != nil {
					t.Errorf("解析默认路由失败: %v", err)
				}
				if dest != nil {
					t.Errorf("默认路由应该返回nil")
				}

				// 测试CIDR
				dest, err = ParseDestination("192.168.1.0/24")
				if err != nil {
					t.Errorf("解析CIDR失败: %v", err)
				}
				if dest == nil {
					t.Errorf("CIDR解析结果为空")
				}

				// 测试单个IP
				dest, err = ParseDestination("192.168.1.1")
				if err != nil {
					t.Errorf("解析单个IP失败: %v", err)
				}
				if dest == nil {
					t.Errorf("单个IP解析结果为空")
				}

				// 测试无效地址
				_, err = ParseDestination("invalid")
				if err == nil {
					t.Errorf("应该返回错误对于无效地址")
				}
			},
		},
		{
			name: "FormatDestination",
			test: func(t *testing.T) {
				// 测试默认路由
				formatted := FormatDestination(nil)
				if formatted != "default" {
					t.Errorf("默认路由格式化错误: got %s, want default", formatted)
				}

				// 测试网络
				_, network, _ := net.ParseCIDR("192.168.1.0/24")
				formatted = FormatDestination(network)
				if formatted != "192.168.1.0/24" {
					t.Errorf("网络格式化错误: got %s, want 192.168.1.0/24", formatted)
				}
			},
		},
		{
			name: "IsDefaultRoute",
			test: func(t *testing.T) {
				// 测试默认路由
				if !IsDefaultRoute(nil) {
					t.Errorf("nil应该被识别为默认路由")
				}

				// 测试IPv4默认路由
				_, defaultRoute, _ := net.ParseCIDR("0.0.0.0/0")
				if !IsDefaultRoute(defaultRoute) {
					t.Errorf("0.0.0.0/0应该被识别为默认路由")
				}

				// 测试非默认路由
				_, normalRoute, _ := net.ParseCIDR("192.168.1.0/24")
				if IsDefaultRoute(normalRoute) {
					t.Errorf("192.168.1.0/24不应该被识别为默认路由")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, tt.test)
	}
}

// TestErrorTypes 测试错误类型
func TestErrorTypes(t *testing.T) {
	tests := []struct {
		name     string
		err      *Error
		expected string
	}{
		{
			name: "简单错误",
			err: &Error{
				Code:    ErrRouteNotFound,
				Message: "路由未找到",
			},
			expected: "路由未找到",
		},
		{
			name: "带详细信息的错误",
			err: &Error{
				Code:    ErrInvalidDestination,
				Message: "无效的目标地址",
				Details: "地址格式不正确",
			},
			expected: "无效的目标地址: 地址格式不正确",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Error() != tt.expected {
				t.Errorf("错误信息不匹配: got %s, want %s", tt.err.Error(), tt.expected)
			}
		})
	}
}

// BenchmarkRouteOperations 基准测试路由操作
func BenchmarkRouteOperations(b *testing.B) {

	_, dest, err := net.ParseCIDR("192.168.1.0/24")
	if err != nil {
		b.Fatalf("解析目标网络失败: %v", err)
	}

	route := &RouteConfig{
		Destination: dest,
		Gateway:     net.ParseIP("192.168.1.1"),
		Interface:   "eth0",
		Table:       DefaultTable,
		Comment:     "基准测试路由",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// 模拟路由配置验证
		if route.Destination == nil {
			b.Fatal("目标地址为空")
		}
		if route.Gateway == nil {
			b.Fatal("网关地址为空")
		}
	}
}
