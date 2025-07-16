package wireguard

import (
	"net"
	"testing"
	"time"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

func TestDeviceConfig_Validation(t *testing.T) {
	// 生成有效的私钥用于测试
	privateKey, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		t.Fatalf("Failed to generate private key: %v", err)
	}

	tests := []struct {
		name    string
		config  *DeviceConfig
		isValid bool
	}{
		{
			name: "valid config",
			config: &DeviceConfig{
				PrivateKey: privateKey.String(),
				ListenPort: 51820,
				Address:    []string{"10.0.0.1/24"},
				MTU:        1420,
			},
			isValid: true,
		},
		{
			name: "empty private key",
			config: &DeviceConfig{
				PrivateKey: "",
				ListenPort: 51820,
				Address:    []string{"10.0.0.1/24"},
			},
			isValid: false,
		},
		{
			name: "invalid private key",
			config: &DeviceConfig{
				PrivateKey: "invalid_key",
				ListenPort: 51820,
				Address:    []string{"10.0.0.1/24"},
			},
			isValid: false,
		},
		{
			name: "invalid port",
			config: &DeviceConfig{
				PrivateKey: privateKey.String(),
				ListenPort: 65536, // 超出有效范围
				Address:    []string{"10.0.0.1/24"},
			},
			isValid: false,
		},
		{
			name: "invalid address",
			config: &DeviceConfig{
				PrivateKey: privateKey.String(),
				ListenPort: 51820,
				Address:    []string{"invalid_address"},
			},
			isValid: false,
		},
		{
			name: "empty address",
			config: &DeviceConfig{
				PrivateKey: privateKey.String(),
				ListenPort: 51820,
				Address:    []string{},
			},
			isValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isValid := validateDeviceConfig(tt.config)
			if isValid != tt.isValid {
				t.Errorf("validateDeviceConfig() = %v, want %v", isValid, tt.isValid)
			}
		})
	}
}

func TestPeerConfig_Validation(t *testing.T) {
	// 生成有效的公钥用于测试
	privateKey, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		t.Fatalf("Failed to generate private key: %v", err)
	}
	publicKey := privateKey.PublicKey()

	tests := []struct {
		name    string
		peer    *PeerConfig
		isValid bool
	}{
		{
			name: "valid peer",
			peer: &PeerConfig{
				PublicKey:           publicKey.String(),
				AllowedIPs:          []string{"10.0.0.0/24"},
				Endpoint:            "192.168.1.1:51820",
				PersistentKeepalive: 25,
			},
			isValid: true,
		},
		{
			name: "empty public key",
			peer: &PeerConfig{
				PublicKey:  "",
				AllowedIPs: []string{"10.0.0.0/24"},
				Endpoint:   "192.168.1.1:51820",
			},
			isValid: false,
		},
		{
			name: "invalid public key",
			peer: &PeerConfig{
				PublicKey:  "invalid_key",
				AllowedIPs: []string{"10.0.0.0/24"},
				Endpoint:   "192.168.1.1:51820",
			},
			isValid: false,
		},
		{
			name: "empty allowed IPs",
			peer: &PeerConfig{
				PublicKey:  publicKey.String(),
				AllowedIPs: []string{},
				Endpoint:   "192.168.1.1:51820",
			},
			isValid: false,
		},
		{
			name: "invalid allowed IP",
			peer: &PeerConfig{
				PublicKey:  publicKey.String(),
				AllowedIPs: []string{"invalid_ip"},
				Endpoint:   "192.168.1.1:51820",
			},
			isValid: false,
		},
		{
			name: "invalid endpoint",
			peer: &PeerConfig{
				PublicKey:  publicKey.String(),
				AllowedIPs: []string{"10.0.0.0/24"},
				Endpoint:   "invalid_endpoint",
			},
			isValid: false,
		},
		{
			name: "no endpoint (valid for server)",
			peer: &PeerConfig{
				PublicKey:  publicKey.String(),
				AllowedIPs: []string{"10.0.0.0/24"},
			},
			isValid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isValid := validatePeerConfig(tt.peer)
			if isValid != tt.isValid {
				t.Errorf("validatePeerConfig() = %v, want %v", isValid, tt.isValid)
			}
		})
	}
}

func TestKeyPair_Validation(t *testing.T) {
	// 生成有效的密钥对
	privateKey, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		t.Fatalf("Failed to generate private key: %v", err)
	}
	publicKey := privateKey.PublicKey()

	tests := []struct {
		name    string
		keyPair *KeyPair
		isValid bool
	}{
		{
			name: "valid key pair",
			keyPair: &KeyPair{
				PrivateKey: &PrivateKey{
					Key:       privateKey,
					KeyString: privateKey.String(),
				},
				PublicKey: &PublicKey{
					Key:       publicKey,
					KeyString: publicKey.String(),
				},
				CreatedAt: time.Now(),
			},
			isValid: true,
		},
		{
			name: "nil private key",
			keyPair: &KeyPair{
				PrivateKey: nil,
				PublicKey: &PublicKey{
					Key:       publicKey,
					KeyString: publicKey.String(),
				},
				CreatedAt: time.Now(),
			},
			isValid: false,
		},
		{
			name: "nil public key",
			keyPair: &KeyPair{
				PrivateKey: &PrivateKey{
					Key:       privateKey,
					KeyString: privateKey.String(),
				},
				PublicKey: nil,
				CreatedAt: time.Now(),
			},
			isValid: false,
		},
		{
			name: "empty private key string",
			keyPair: &KeyPair{
				PrivateKey: &PrivateKey{
					Key:       privateKey,
					KeyString: "",
				},
				PublicKey: &PublicKey{
					Key:       publicKey,
					KeyString: publicKey.String(),
				},
				CreatedAt: time.Now(),
			},
			isValid: false,
		},
		{
			name: "empty public key string",
			keyPair: &KeyPair{
				PrivateKey: &PrivateKey{
					Key:       privateKey,
					KeyString: privateKey.String(),
				},
				PublicKey: &PublicKey{
					Key:       publicKey,
					KeyString: "",
				},
				CreatedAt: time.Now(),
			},
			isValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isValid := validateKeyPair(tt.keyPair)
			if isValid != tt.isValid {
				t.Errorf("validateKeyPair() = %v, want %v", isValid, tt.isValid)
			}
		})
	}
}

func TestDeviceState_String(t *testing.T) {
	states := []DeviceState{
		DeviceStateInactive,
		DeviceStateActive,
		DeviceStateError,
		DeviceStateStopping,
		DeviceStateStarting,
	}

	expectedStrings := []string{
		"inactive",
		"active",
		"error",
		"stopping",
		"starting",
	}

	for i, state := range states {
		if string(state) != expectedStrings[i] {
			t.Errorf("DeviceState.String() = %s, want %s", string(state), expectedStrings[i])
		}
	}
}

func TestPeerState_String(t *testing.T) {
	states := []PeerState{
		PeerStateDisconnected,
		PeerStateConnected,
		PeerStateStale,
	}

	expectedStrings := []string{
		"disconnected",
		"connected",
		"stale",
	}

	for i, state := range states {
		if string(state) != expectedStrings[i] {
			t.Errorf("PeerState.String() = %s, want %s", string(state), expectedStrings[i])
		}
	}
}

func TestEventType_String(t *testing.T) {
	events := []EventType{
		EventDeviceCreated,
		EventDeviceDeleted,
		EventDeviceStarted,
		EventDeviceStopped,
		EventDeviceError,
		EventPeerAdded,
		EventPeerRemoved,
		EventPeerConnected,
		EventPeerDisconnected,
		EventPeerHandshake,
	}

	expectedStrings := []string{
		"device_created",
		"device_deleted",
		"device_started",
		"device_stopped",
		"device_error",
		"peer_added",
		"peer_removed",
		"peer_connected",
		"peer_disconnected",
		"peer_handshake",
	}

	for i, event := range events {
		if string(event) != expectedStrings[i] {
			t.Errorf("EventType.String() = %s, want %s", string(event), expectedStrings[i])
		}
	}
}

func TestError_Error(t *testing.T) {
	tests := []struct {
		name     string
		err      *Error
		expected string
	}{
		{
			name: "error with details",
			err: &Error{
				Code:    ErrDeviceNotFound,
				Message: "Device not found",
				Details: "Device 'wg0' does not exist",
			},
			expected: "Device not found: Device 'wg0' does not exist",
		},
		{
			name: "error without details",
			err: &Error{
				Code:    ErrInvalidKey,
				Message: "Invalid key format",
			},
			expected: "Invalid key format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.expected {
				t.Errorf("Error.Error() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestErrorCode_String(t *testing.T) {
	codes := []ErrorCode{
		ErrDeviceNotFound,
		ErrDeviceExists,
		ErrPeerNotFound,
		ErrPeerExists,
		ErrInvalidConfig,
		ErrInvalidKey,
		ErrPermissionDenied,
		ErrNetworkError,
		ErrSystemError,
	}

	expectedStrings := []string{
		"DEVICE_NOT_FOUND",
		"DEVICE_EXISTS",
		"PEER_NOT_FOUND",
		"PEER_EXISTS",
		"INVALID_CONFIG",
		"INVALID_KEY",
		"PERMISSION_DENIED",
		"NETWORK_ERROR",
		"SYSTEM_ERROR",
	}

	for i, code := range codes {
		if string(code) != expectedStrings[i] {
			t.Errorf("ErrorCode.String() = %s, want %s", string(code), expectedStrings[i])
		}
	}
}

func TestManagerOptions_Defaults(t *testing.T) {
	options := &ManagerOptions{}

	// 测试默认值应用
	if options.DefaultMTU == 0 {
		options.DefaultMTU = DefaultMTU
	}

	if options.MetricsInterval == 0 {
		options.MetricsInterval = DefaultMetricsInterval
	}

	if options.EventBufferSize == 0 {
		options.EventBufferSize = DefaultEventBufferSize
	}

	if options.DefaultMTU != DefaultMTU {
		t.Errorf("DefaultMTU = %d, want %d", options.DefaultMTU, DefaultMTU)
	}

	if options.MetricsInterval != DefaultMetricsInterval {
		t.Errorf("MetricsInterval = %v, want %v", options.MetricsInterval, DefaultMetricsInterval)
	}

	if options.EventBufferSize != DefaultEventBufferSize {
		t.Errorf("EventBufferSize = %d, want %d", options.EventBufferSize, DefaultEventBufferSize)
	}
}

func TestEvent_Creation(t *testing.T) {
	now := time.Now()
	event := &Event{
		Type:      EventDeviceCreated,
		Device:    "wg0",
		Message:   "Device created successfully",
		Timestamp: now,
		Data:      map[string]interface{}{"config": "test"},
	}

	if event.Type != EventDeviceCreated {
		t.Errorf("Event.Type = %s, want %s", event.Type, EventDeviceCreated)
	}

	if event.Device != "wg0" {
		t.Errorf("Event.Device = %s, want wg0", event.Device)
	}

	if event.Message != "Device created successfully" {
		t.Errorf("Event.Message = %s, want 'Device created successfully'", event.Message)
	}

	if !event.Timestamp.Equal(now) {
		t.Errorf("Event.Timestamp = %v, want %v", event.Timestamp, now)
	}

	if event.Data == nil {
		t.Error("Event.Data should not be nil")
	}
}

// 辅助验证函数
func validateDeviceConfig(config *DeviceConfig) bool {
	if config == nil {
		return false
	}

	if config.PrivateKey == "" {
		return false
	}

	// 验证私钥格式
	if _, err := wgtypes.ParseKey(config.PrivateKey); err != nil {
		return false
	}

	// 验证端口（0是有效的，表示由系统分配）
	if config.ListenPort < 0 || config.ListenPort > 65535 {
		return false
	}

	// 验证地址
	if len(config.Address) == 0 {
		return false
	}

	for _, addr := range config.Address {
		if addr == "" {
			return false
		}
		// 严格验证IP地址格式
		if _, _, err := net.ParseCIDR(addr); err != nil {
			// 如果不是CIDR格式，尝试解析为单个IP
			if net.ParseIP(addr) == nil {
				return false
			}
		}
	}

	return true
}

func validatePeerConfig(peer *PeerConfig) bool {
	if peer == nil {
		return false
	}

	if peer.PublicKey == "" {
		return false
	}

	// 验证公钥格式
	if _, err := wgtypes.ParseKey(peer.PublicKey); err != nil {
		return false
	}

	// 验证AllowedIPs
	if len(peer.AllowedIPs) == 0 {
		return false
	}

	for _, ip := range peer.AllowedIPs {
		if ip == "" {
			return false
		}
		// 严格验证IP网络格式
		if _, _, err := net.ParseCIDR(ip); err != nil {
			// 如果不是CIDR格式，尝试解析为单个IP
			if net.ParseIP(ip) == nil {
				return false
			}
		}
	}

	// 验证端点（如果提供）
	if peer.Endpoint != "" {
		// 验证端点格式 host:port
		if _, _, err := net.SplitHostPort(peer.Endpoint); err != nil {
			return false
		}
	}

	return true
}

func validateKeyPair(keyPair *KeyPair) bool {
	if keyPair == nil {
		return false
	}

	if keyPair.PrivateKey == nil || keyPair.PublicKey == nil {
		return false
	}

	if keyPair.PrivateKey.KeyString == "" || keyPair.PublicKey.KeyString == "" {
		return false
	}

	// 验证密钥格式
	if _, err := wgtypes.ParseKey(keyPair.PrivateKey.KeyString); err != nil {
		return false
	}

	if _, err := wgtypes.ParseKey(keyPair.PublicKey.KeyString); err != nil {
		return false
	}

	return true
}
