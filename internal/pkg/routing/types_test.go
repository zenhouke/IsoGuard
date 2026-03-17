package routing

import (
	"net"
	"testing"
	"time"
)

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
func TestRouteType(t *testing.T) {
	tests := []struct {
		routeType RouteType
		name      string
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
		t.Run(tt.name, func(t *testing.T) {
			netlinkType := RouteTypeToNetlink(tt.routeType)
			if netlinkType <= 0 {
				t.Errorf("RouteTypeToNetlink(%v) = %d, should > 0", tt.routeType, netlinkType)
			}
			convertedType := NetlinkToRouteType(netlinkType)
			if convertedType != tt.routeType {
				t.Errorf("NetlinkToRouteType(%d) = %v, want %v", netlinkType, convertedType, tt.routeType)
			}
		})
	}
}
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
				t.Errorf("state cannot be empty")
			}
		})
	}
}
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
				t.Errorf("action %d value should be %d", action, i)
			}
		})
	}
}
func TestRuleState(t *testing.T) {
	states := []RuleState{
		RuleStateActive,
		RuleStateInactive,
		RuleStateError,
	}
	for _, state := range states {
		t.Run(string(state), func(t *testing.T) {
			if state == "" {
				t.Errorf("rule state cannot be empty")
			}
		})
	}
}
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
				t.Errorf("event type cannot be empty")
			}
		})
	}
}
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
				t.Errorf("error code cannot be empty")
			}
		})
	}
}
func TestParseDestination(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectError bool
		expectNil   bool
	}{
		{
			name:      "default route - default",
			input:     "default",
			expectNil: true,
		},
		{
			name:      "default route - 0.0.0.0/0",
			input:     "0.0.0.0/0",
			expectNil: true,
		},
		{
			name:      "default route - ::/0",
			input:     "::/0",
			expectNil: true,
		},
		{
			name:  "valid IPv4 CIDR",
			input: "192.168.1.0/24",
		},
		{
			name:  "single IPv4 address",
			input: "192.168.1.1",
		},
		{
			name:        "invalid address",
			input:       "invalid-address",
			expectError: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseDestination(tt.input)
			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			if tt.expectNil {
				if result != nil {
					t.Errorf("expected nil but got: %v", result)
				}
			} else {
				if result == nil {
					t.Errorf("expected network but got nil")
				}
			}
		})
	}
}
func TestFormatDestination(t *testing.T) {
	tests := []struct {
		name     string
		input    *net.IPNet
		expected string
	}{
		{
			name:     "nil network",
			input:    nil,
			expected: "default",
		},
		{
			name:     "IPv4 network",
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
func TestIsDefaultRoute(t *testing.T) {
	tests := []struct {
		name     string
		input    *net.IPNet
		expected bool
	}{
		{
			name:     "nil network",
			input:    nil,
			expected: true,
		},
		{
			name:     "IPv4 default route",
			input:    parseIPNet("0.0.0.0/0"),
			expected: true,
		},
		{
			name:     "non-default IPv4 route",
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
func TestEventStruct(t *testing.T) {
	event := &Event{
		Type:      EventRouteAdded,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"route": "192.168.1.0/24",
			"table": 254,
		},
		Message: "route added",
	}
	if event.Type != EventRouteAdded {
		t.Errorf("Type = %s, want %s", event.Type, EventRouteAdded)
	}
	if event.Message == "" {
		t.Errorf("Message cannot be empty")
	}
	if event.Data == nil {
		t.Errorf("Data cannot be empty")
	}
	if data, ok := event.Data.(map[string]interface{}); ok {
		if route, exists := data["route"]; !exists || route != "192.168.1.0/24" {
			t.Errorf("Data[route] = %v, want 192.168.1.0/24", route)
		}
	} else {
		t.Errorf("Data type conversion failed")
	}
}
func TestErrorStruct(t *testing.T) {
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
				Message: "invalid destination",
				Details: "address format is incorrect",
			},
			expected: "invalid destination: address format is incorrect",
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
func TestVethPairConfigStruct(t *testing.T) {
	config := &VethPairConfig{
		Name1: "veth0",
		Name2: "veth1",
		IP1:   "192.168.1.1/24",
		IP2:   "192.168.1.2/24",
	}
	if config.Name1 != "veth0" {
		t.Errorf("Name1 = %s, want veth0", config.Name1)
	}
	if config.Name2 != "veth1" {
		t.Errorf("Name2 = %s, want veth1", config.Name2)
	}
	if _, _, err := net.ParseCIDR(config.IP1); err != nil {
		t.Errorf("IP1 format invalid: %s", config.IP1)
	}
	if _, _, err := net.ParseCIDR(config.IP2); err != nil {
		t.Errorf("IP2 format invalid: %s", config.IP2)
	}
}
func parseIPNet(cidr string) *net.IPNet {
	_, network, err := net.ParseCIDR(cidr)
	if err != nil {
		panic(err)
	}
	return network
}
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
			b.Fatalf("parse failed: %v", err)
		}
	}
}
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
			b.Fatal("format destination result is empty")
		}
	}
}
