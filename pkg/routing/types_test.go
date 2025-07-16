package routing

import (
	"net"
	"testing"
	"time"
)

// TestConstants 测试常量定义
func TestConstants(t *testing.T) {
	tests := []struct {
		name     string
		value    interface{}
		expected interface{}
	}{
		{"DefaultTable", DefaultTable, 254},
		{"LocalTable", LocalTable, 255},
		{"MaxTableID", MaxTableID, 2147483647},
		{"DefaultMetricsInterval", DefaultMetricsInterval, 30 * time.Second},
		{"DefaultEventBufferSize", DefaultEventBufferSize, 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.value != tt.expected {
				t.Errorf("%s = %v, want %v", tt.name, tt.value, tt.expected)
			}
		})
	}
}

// TestRouteType 测试路由类型枚举
func TestRouteType(t *testing.T) {
	tests := []struct {
		routeType RouteType
		name      string
	}{
		{RouteTypeUnicast, "单播路由"},
		{RouteTypeLocal, "本地路由"},
		{RouteTypeBroadcast, "广播路由"},
		{RouteTypeMulticast, "多播路由"},
		{RouteTypeBlackhole, "黑洞路由"},
		{RouteTypeUnreachable, "不可达路由"},
		{RouteTypeProhibit, "禁止路由"},
		{RouteTypeThrow, "抛出路由"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 测试类型转换
			netlinkType := RouteTypeToNetlink(tt.routeType)
			if netlinkType <= 0 {
				t.Errorf("RouteTypeToNetlink(%v) = %d, 应该 > 0", tt.routeType, netlinkType)
			}

			// 测试反向转换
			convertedType := NetlinkToRouteType(netlinkType)
			if convertedType != tt.routeType {
				t.Errorf("NetlinkToRouteType(%d) = %v, want %v", netlinkType, convertedType, tt.routeType)
			}
		})
	}
}

// TestRouteState 测试路由状态枚举
func TestRouteState(t *testing.T) {
	states := []RouteState{
		RouteStateActive,
		RouteStateInactive,
		RouteStatePending,
		RouteStateError,
	}

	for _, state := range states {
		t.Run(string(state), func(t *testing.T) {
			if state == "" {
				t.Errorf("状态不能为空")
			}
		})
	}
}

// TestRuleAction 测试规则动作枚举
func TestRuleAction(t *testing.T) {
	actions := []RuleAction{
		RuleActionToTable,
		RuleActionGoto,
		RuleActionNop,
		RuleActionUnreachable,
		RuleActionProhibit,
		RuleActionBlackhole,
	}

	for i, action := range actions {
		t.Run("Action"+string(rune(i)), func(t *testing.T) {
			if int(action) != i {
				t.Errorf("动作 %d 的值应该是 %d", action, i)
			}
		})
	}
}

// TestRuleState 测试规则状态枚举
func TestRuleState(t *testing.T) {
	states := []RuleState{
		RuleStateActive,
		RuleStateInactive,
		RuleStateError,
	}

	for _, state := range states {
		t.Run(string(state), func(t *testing.T) {
			if state == "" {
				t.Errorf("规则状态不能为空")
			}
		})
	}
}

// TestEventType 测试事件类型枚举
func TestEventType(t *testing.T) {
	events := []EventType{
		EventRouteAdded,
		EventRouteDeleted,
		EventRouteUpdated,
		EventRuleAdded,
		EventRuleDeleted,
		EventRuleUpdated,
		EventForwardEnabled,
		EventForwardDisabled,
		EventNATEnabled,
		EventNATDisabled,
		EventError,
	}

	for _, event := range events {
		t.Run(string(event), func(t *testing.T) {
			if event == "" {
				t.Errorf("事件类型不能为空")
			}
		})
	}
}

// TestErrorCode 测试错误代码枚举
func TestErrorCode(t *testing.T) {
	codes := []ErrorCode{
		ErrRouteNotFound,
		ErrRouteExists,
		ErrRuleNotFound,
		ErrRuleExists,
		ErrInvalidDestination,
		ErrInvalidGateway,
		ErrInvalidInterface,
		ErrPermissionDenied,
		ErrSystemError,
		ErrNetworkError,
	}

	for _, code := range codes {
		t.Run(string(code), func(t *testing.T) {
			if code == "" {
				t.Errorf("错误代码不能为空")
			}
		})
	}
}

// TestParseDestination 测试目标地址解析
func TestParseDestination(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectError bool
		expectNil   bool
	}{
		{
			name:      "默认路由 - default",
			input:     "default",
			expectNil: true,
		},
		{
			name:      "默认路由 - 0.0.0.0/0",
			input:     "0.0.0.0/0",
			expectNil: true,
		},
		{
			name:      "默认路由 - ::/0",
			input:     "::/0",
			expectNil: true,
		},
		{
			name:  "有效的IPv4 CIDR",
			input: "192.168.1.0/24",
		},
		{
			name:  "单个IPv4地址",
			input: "192.168.1.1",
		},
		{
			name:        "无效的地址",
			input:       "invalid-address",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseDestination(tt.input)

			if tt.expectError {
				if err == nil {
					t.Errorf("期望错误但没有返回错误")
				}
				return
			}

			if err != nil {
				t.Errorf("不期望错误但返回了错误: %v", err)
				return
			}

			if tt.expectNil {
				if result != nil {
					t.Errorf("期望返回nil但返回了: %v", result)
				}
			} else {
				if result == nil {
					t.Errorf("期望返回网络但返回了nil")
				}
			}
		})
	}
}

// TestFormatDestination 测试目标地址格式化
func TestFormatDestination(t *testing.T) {
	tests := []struct {
		name     string
		input    *net.IPNet
		expected string
	}{
		{
			name:     "nil网络",
			input:    nil,
			expected: "default",
		},
		{
			name:     "IPv4网络",
			input:    parseIPNet("192.168.1.0/24"),
			expected: "192.168.1.0/24",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatDestination(tt.input)
			if result != tt.expected {
				t.Errorf("FormatDestination() = %s, want %s", result, tt.expected)
			}
		})
	}
}

// TestIsDefaultRoute 测试默认路由判断
func TestIsDefaultRoute(t *testing.T) {
	tests := []struct {
		name     string
		input    *net.IPNet
		expected bool
	}{
		{
			name:     "nil网络",
			input:    nil,
			expected: true,
		},
		{
			name:     "IPv4默认路由",
			input:    parseIPNet("0.0.0.0/0"),
			expected: true,
		},
		{
			name:     "非默认IPv4路由",
			input:    parseIPNet("192.168.1.0/24"),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsDefaultRoute(tt.input)
			if result != tt.expected {
				t.Errorf("IsDefaultRoute() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// TestManagerOptionsStruct 测试管理器选项结构
func TestManagerOptionsStruct(t *testing.T) {
	options := &ManagerOptions{
		DefaultTable:      100,
		MetricsInterval:   60 * time.Second,
		EventBufferSize:   500,
		EnableIPv4Forward: true,
		EnableIPv6Forward: false,
		LogLevel:          "debug",
		LogFile:           "/var/log/routing.log",
	}

	// 验证字段值
	if options.DefaultTable != 100 {
		t.Errorf("DefaultTable = %d, want 100", options.DefaultTable)
	}
	if options.MetricsInterval != 60*time.Second {
		t.Errorf("MetricsInterval = %v, want %v", options.MetricsInterval, 60*time.Second)
	}
	if options.EventBufferSize != 500 {
		t.Errorf("EventBufferSize = %d, want 500", options.EventBufferSize)
	}
	if !options.EnableIPv4Forward {
		t.Errorf("EnableIPv4Forward = %v, want true", options.EnableIPv4Forward)
	}
	if options.EnableIPv6Forward {
		t.Errorf("EnableIPv6Forward = %v, want false", options.EnableIPv6Forward)
	}
	if options.LogLevel != "debug" {
		t.Errorf("LogLevel = %s, want debug", options.LogLevel)
	}
}

// TestEventStruct 测试事件结构
func TestEventStruct(t *testing.T) {
	event := &Event{
		Type:      EventRouteAdded,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"route": "192.168.1.0/24",
			"table": 254,
		},
		Message: "路由已添加",
	}

	// 验证事件字段
	if event.Type != EventRouteAdded {
		t.Errorf("Type = %s, want %s", event.Type, EventRouteAdded)
	}
	if event.Message == "" {
		t.Errorf("Message不能为空")
	}
	if event.Data == nil {
		t.Errorf("Data不能为空")
	}

	// 验证Data字段的内容
	if data, ok := event.Data.(map[string]interface{}); ok {
		if route, exists := data["route"]; !exists || route != "192.168.1.0/24" {
			t.Errorf("Data[route] = %v, want 192.168.1.0/24", route)
		}
	} else {
		t.Errorf("Data类型转换失败")
	}
}

// TestErrorStruct 测试错误结构
func TestErrorStruct(t *testing.T) {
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
			result := tt.err.Error()
			if result != tt.expected {
				t.Errorf("Error() = %s, want %s", result, tt.expected)
			}
		})
	}
}

// TestVethPairConfigStruct 测试Veth对配置结构
func TestVethPairConfigStruct(t *testing.T) {
	config := &VethPairConfig{
		Name1: "veth0",
		Name2: "veth1",
		IP1:   "192.168.1.1/24",
		IP2:   "192.168.1.2/24",
	}

	// 验证基本字段
	if config.Name1 != "veth0" {
		t.Errorf("Name1 = %s, want veth0", config.Name1)
	}
	if config.Name2 != "veth1" {
		t.Errorf("Name2 = %s, want veth1", config.Name2)
	}

	// 验证IP地址格式
	if _, _, err := net.ParseCIDR(config.IP1); err != nil {
		t.Errorf("IP1格式无效: %s", config.IP1)
	}
	if _, _, err := net.ParseCIDR(config.IP2); err != nil {
		t.Errorf("IP2格式无效: %s", config.IP2)
	}
}

// parseIPNet 解析IP网络（测试辅助函数）
func parseIPNet(cidr string) *net.IPNet {
	_, network, err := net.ParseCIDR(cidr)
	if err != nil {
		panic(err)
	}
	return network
}

// BenchmarkParseDestination 基准测试目标地址解析
func BenchmarkParseDestination(b *testing.B) {
	destinations := []string{
		"default",
		"0.0.0.0/0",
		"192.168.1.0/24",
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.1.1",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dest := destinations[i%len(destinations)]
		_, err := ParseDestination(dest)
		if err != nil && dest != "default" && dest != "0.0.0.0/0" {
			b.Fatalf("解析失败: %v", err)
		}
	}
}

// BenchmarkFormatDestination 基准测试目标地址格式化
func BenchmarkFormatDestination(b *testing.B) {
	networks := []*net.IPNet{
		nil,
		parseIPNet("192.168.1.0/24"),
		parseIPNet("10.0.0.0/8"),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		network := networks[i%len(networks)]
		result := FormatDestination(network)
		if result == "" {
			b.Fatal("格式化结果为空")
		}
	}
}
