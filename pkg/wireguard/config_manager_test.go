package wireguard

import (
	"os"
	"strings"
	"testing"
)

func TestNewConfigManager(t *testing.T) {
	tests := []struct {
		name      string
		configDir string
		wantError bool
	}{
		{
			name:      "valid directory",
			configDir: "/tmp/test_configs",
			wantError: false,
		},
		{
			name:      "empty directory path",
			configDir: "",
			wantError: false, // 应该使用默认路径
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 清理
			if tt.configDir != "" {
				defer os.RemoveAll(tt.configDir)
			}

			cm, err := NewConfigManager(tt.configDir)
			if (err != nil) != tt.wantError {
				t.Errorf("NewConfigManager() error = %v, wantError %v", err, tt.wantError)
				return
			}

			if !tt.wantError && cm == nil {
				t.Error("NewConfigManager() returned nil manager")
			}
		})
	}
}

func TestConfigManager_CreateServerConfig(t *testing.T) {
	cm, err := NewConfigManager("/tmp/test_configs_server")
	if err != nil {
		t.Fatalf("Failed to create config manager: %v", err)
	}
	defer os.RemoveAll("/tmp/test_configs_server")

	tests := []struct {
		name      string
		network   string
		port      int
		wantError bool
	}{
		{
			name:      "valid IPv4 network",
			network:   "10.0.0.1/24",
			port:      51820,
			wantError: false,
		},
		{
			name:      "valid IPv6 network",
			network:   "fd00::/64",
			port:      51821,
			wantError: false,
		},
		{
			name:      "invalid network",
			network:   "invalid_network",
			port:      51820,
			wantError: true,
		},
		{
			name:      "invalid port",
			network:   "10.0.0.0/24",
			port:      0,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config, err := cm.CreateServerConfig(tt.network, tt.port)
			if (err != nil) != tt.wantError {
				t.Errorf("CreateServerConfig() error = %v, wantError %v", err, tt.wantError)
				return
			}

			if !tt.wantError {
				if config == nil {
					t.Error("CreateServerConfig() returned nil config")
					return
				}

				if config.ListenPort != tt.port {
					t.Errorf("CreateServerConfig() port = %d, want %d", config.ListenPort, tt.port)
				}

				if len(config.Address) == 0 {
					t.Error("CreateServerConfig() address is empty")
				}

				if len(config.PrivateKey) == 0 {
					t.Error("CreateServerConfig() private key is empty")
				}

				// 验证密钥格式
				if !isValidBase64Key(config.PrivateKey) {
					t.Error("CreateServerConfig() generated invalid private key")
				}
			}
		})
	}
}

func TestConfigManager_CreateClientConfig(t *testing.T) {
	cm, err := NewConfigManager("/tmp/test_configs_client")
	if err != nil {
		t.Fatalf("Failed to create config manager: %v", err)
	}
	defer os.RemoveAll("/tmp/test_configs_client")

	tests := []struct {
		name           string
		serverEndpoint string
		allowedIPs     []string
		wantError      bool
	}{
		{
			name:           "valid endpoint and IPs",
			serverEndpoint: "server.example.com:51820",
			allowedIPs:     []string{"10.0.0.0/24", "192.168.1.0/24"},
			wantError:      false,
		},
		{
			name:           "valid IP endpoint",
			serverEndpoint: "192.168.1.1:51820",
			allowedIPs:     []string{"0.0.0.0/0"},
			wantError:      false,
		},
		{
			name:           "invalid endpoint",
			serverEndpoint: "invalid_endpoint",
			allowedIPs:     []string{"10.0.0.0/24"},
			wantError:      true,
		},
		{
			name:           "empty allowed IPs",
			serverEndpoint: "server.example.com:51820",
			allowedIPs:     []string{},
			wantError:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config, err := cm.CreateClientConfig(tt.serverEndpoint, tt.allowedIPs)
			if (err != nil) != tt.wantError {
				t.Errorf("CreateClientConfig() error = %v, wantError %v", err, tt.wantError)
				return
			}

			if !tt.wantError {
				if config == nil {
					t.Error("CreateClientConfig() returned nil config")
					return
				}

				if len(config.PrivateKey) == 0 {
					t.Error("CreateClientConfig() private key is empty")
				}

				if len(config.Peers) != 1 {
					t.Errorf("CreateClientConfig() peers count = %d, want 1", len(config.Peers))
				}

				peer := config.Peers[0]
				if peer.Endpoint != tt.serverEndpoint {
					t.Errorf("CreateClientConfig() endpoint = %s, want %s", peer.Endpoint, tt.serverEndpoint)
				}

				if len(peer.AllowedIPs) != len(tt.allowedIPs) {
					t.Errorf("CreateClientConfig() allowed IPs count = %d, want %d", len(peer.AllowedIPs), len(tt.allowedIPs))
				}
			}
		})
	}
}

func TestConfigManager_GenerateAndParseConfig(t *testing.T) {
	cm, err := NewConfigManager("/tmp/test_configs_generate")
	if err != nil {
		t.Fatalf("Failed to create config manager: %v", err)
	}
	defer os.RemoveAll("/tmp/test_configs_generate")

	// 创建测试配置
	originalConfig, err := cm.CreateServerConfig("10.0.0.0/24", 51820)
	if err != nil {
		t.Fatalf("CreateServerConfig() failed: %v", err)
	}

	// 生成配置文件
	configText, err := cm.GenerateConfig(originalConfig)
	if err != nil {
		t.Fatalf("GenerateConfig() failed: %v", err)
	}

	if len(configText) == 0 {
		t.Error("GenerateConfig() returned empty config")
	}

	// 验证配置文件包含必要的部分
	if !strings.Contains(configText, "[Interface]") {
		t.Error("Generated config missing [Interface] section")
	}

	if !strings.Contains(configText, "PrivateKey") {
		t.Error("Generated config missing PrivateKey")
	}

	if !strings.Contains(configText, "ListenPort") {
		t.Error("Generated config missing ListenPort")
	}

	// 解析配置文件
	parsedConfig, err := cm.ParseConfig(configText)
	if err != nil {
		t.Fatalf("ParseConfig() failed: %v", err)
	}

	// 验证解析的配置与原配置匹配
	if parsedConfig.PrivateKey != originalConfig.PrivateKey {
		t.Error("Parsed private key does not match original")
	}

	if parsedConfig.ListenPort != originalConfig.ListenPort {
		t.Errorf("Parsed listen port = %d, want %d", parsedConfig.ListenPort, originalConfig.ListenPort)
	}

	if len(parsedConfig.Address) != len(originalConfig.Address) {
		t.Errorf("Parsed address count = %d, want %d", len(parsedConfig.Address), len(originalConfig.Address))
	}
}

func TestConfigManager_ValidateConfig(t *testing.T) {
	cm, err := NewConfigManager("/tmp/test_configs_validate")
	if err != nil {
		t.Fatalf("Failed to create config manager: %v", err)
	}
	defer os.RemoveAll("/tmp/test_configs_validate")

	// 创建有效配置
	validConfig, err := cm.CreateServerConfig("10.0.0.0/24", 51820)
	if err != nil {
		t.Fatalf("CreateServerConfig() failed: %v", err)
	}

	// 测试有效配置
	err = cm.ValidateConfig(validConfig)
	if err != nil {
		t.Errorf("ValidateConfig() failed for valid config: %v", err)
	}

	// 测试无效配置
	invalidConfigs := []*DeviceConfig{
		{}, // 空配置
		{
			PrivateKey: "invalid_key",
			ListenPort: 51820,
			Address:    []string{"10.0.0.1/24"},
		},
		{
			PrivateKey: validConfig.PrivateKey,
			ListenPort: 0, // 无效端口
			Address:    []string{"10.0.0.1/24"},
		},
		{
			PrivateKey: validConfig.PrivateKey,
			ListenPort: 51820,
			Address:    []string{"invalid_address"}, // 无效地址
		},
	}

	for i, invalidConfig := range invalidConfigs {
		err = cm.ValidateConfig(invalidConfig)
		if err == nil {
			t.Errorf("ValidateConfig() should fail for invalid config %d", i)
		}
	}
}

func TestConfigManager_ValidatePeer(t *testing.T) {
	cm, err := NewConfigManager("/tmp/test_configs_validate_peer")
	if err != nil {
		t.Fatalf("Failed to create config manager: %v", err)
	}
	defer os.RemoveAll("/tmp/test_configs_validate_peer")

	// 创建有效的Peer配置
	clientConfig, err := cm.CreateClientConfigForTesting("server.example.com:51820", []string{"10.0.0.0/24"})
	if err != nil {
		t.Fatalf("CreateClientConfigForTesting() failed: %v", err)
	}

	validPeer := clientConfig.Peers[0]

	// 测试有效Peer
	err = cm.ValidatePeer(validPeer)
	if err != nil {
		t.Errorf("ValidatePeer() failed for valid peer: %v", err)
	}

	// 测试无效Peer
	invalidPeers := []*PeerConfig{
		{}, // 空配置
		{
			PublicKey:  "invalid_key",
			AllowedIPs: []string{"10.0.0.0/24"},
			Endpoint:   "server.example.com:51820",
		},
		{
			PublicKey:  validPeer.PublicKey,
			AllowedIPs: []string{"invalid_ip"},
			Endpoint:   "server.example.com:51820",
		},
		{
			PublicKey:  validPeer.PublicKey,
			AllowedIPs: []string{"10.0.0.0/24"},
			Endpoint:   "invalid_endpoint",
		},
	}

	for i, invalidPeer := range invalidPeers {
		err = cm.ValidatePeer(invalidPeer)
		if err == nil {
			t.Errorf("ValidatePeer() should fail for invalid peer %d", i)
		}
	}
}

func TestConfigManager_PeerManagement(t *testing.T) {
	cm, err := NewConfigManager("/tmp/test_configs_peer_mgmt")
	if err != nil {
		t.Fatalf("Failed to create config manager: %v", err)
	}
	defer os.RemoveAll("/tmp/test_configs_peer_mgmt")

	// 创建服务器配置
	config, err := cm.CreateServerConfig("10.0.0.0/24", 51820)
	if err != nil {
		t.Fatalf("CreateServerConfig() failed: %v", err)
	}

	// 创建客户端配置以获取Peer
	clientConfig, err := cm.CreateClientConfigForTesting("server.example.com:51820", []string{"10.0.0.0/24"})
	if err != nil {
		t.Fatalf("CreateClientConfigForTesting() failed: %v", err)
	}

	peer := clientConfig.Peers[0]

	// 添加Peer到配置
	err = cm.AddPeerToConfig(config, peer)
	if err != nil {
		t.Fatalf("AddPeerToConfig() failed: %v", err)
	}

	if len(config.Peers) != 1 {
		t.Errorf("AddPeerToConfig() peer count = %d, want 1", len(config.Peers))
	}

	// 尝试添加重复的Peer
	err = cm.AddPeerToConfig(config, peer)
	if err == nil {
		t.Error("AddPeerToConfig() should fail for duplicate peer")
	}

	// 更新Peer
	updatedPeer := &PeerConfig{
		PublicKey:           peer.PublicKey,
		AllowedIPs:          []string{"10.0.0.0/16"}, // 更改AllowedIPs
		Endpoint:            peer.Endpoint,
		PersistentKeepalive: 25,
	}

	err = cm.UpdatePeerInConfig(config, updatedPeer)
	if err != nil {
		t.Fatalf("UpdatePeerInConfig() failed: %v", err)
	}

	if config.Peers[0].PersistentKeepalive != 25 {
		t.Errorf("UpdatePeerInConfig() keepalive = %d, want 25", config.Peers[0].PersistentKeepalive)
	}

	// 删除Peer
	err = cm.RemovePeerFromConfig(config, peer.PublicKey)
	if err != nil {
		t.Fatalf("RemovePeerFromConfig() failed: %v", err)
	}

	if len(config.Peers) != 0 {
		t.Errorf("RemovePeerFromConfig() peer count = %d, want 0", len(config.Peers))
	}

	// 尝试删除不存在的Peer
	err = cm.RemovePeerFromConfig(config, peer.PublicKey)
	if err == nil {
		t.Error("RemovePeerFromConfig() should fail for non-existent peer")
	}
}

func TestConfigManager_SaveAndLoadConfig(t *testing.T) {
	configDir := "/tmp/test_configs_save_load"
	cm, err := NewConfigManager(configDir)
	if err != nil {
		t.Fatalf("Failed to create config manager: %v", err)
	}
	defer os.RemoveAll(configDir)

	// 创建配置
	originalConfig, err := cm.CreateServerConfig("10.0.0.0/24", 51820)
	if err != nil {
		t.Fatalf("CreateServerConfig() failed: %v", err)
	}

	// 保存配置
	configName := "test_server"
	err = cm.SaveConfig(configName, originalConfig)
	if err != nil {
		t.Fatalf("SaveConfig() failed: %v", err)
	}

	// 加载配置
	loadedConfig, err := cm.LoadConfig(configName)
	if err != nil {
		t.Fatalf("LoadConfig() failed: %v", err)
	}

	// 验证加载的配置与原配置匹配
	if loadedConfig.PrivateKey != originalConfig.PrivateKey {
		t.Error("Loaded private key does not match original")
	}

	if loadedConfig.ListenPort != originalConfig.ListenPort {
		t.Errorf("Loaded listen port = %d, want %d", loadedConfig.ListenPort, originalConfig.ListenPort)
	}

	// 列出配置
	configs, err := cm.ListConfigs()
	if err != nil {
		t.Fatalf("ListConfigs() failed: %v", err)
	}

	found := false
	for _, name := range configs {
		if name == configName {
			found = true
			break
		}
	}

	if !found {
		t.Error("SavedConfig not found in list")
	}

	// 删除配置
	err = cm.DeleteConfig(configName)
	if err != nil {
		t.Fatalf("DeleteConfig() failed: %v", err)
	}

	// 验证配置已删除
	_, err = cm.LoadConfig(configName)
	if err == nil {
		t.Error("LoadConfig() should fail after deletion")
	}
}

func TestConfigManager_ParseInvalidConfig(t *testing.T) {
	cm, err := NewConfigManager("/tmp/test_configs_parse_invalid")
	if err != nil {
		t.Fatalf("Failed to create config manager: %v", err)
	}
	defer os.RemoveAll("/tmp/test_configs_parse_invalid")

	invalidConfigs := []string{
		"",          // 空配置
		"[Invalid]", // 无效段
		`[Interface]
InvalidKey = value`, // 无效键
		`[Interface]
PrivateKey = invalid_key`, // 无效私钥
		`[Interface]
PrivateKey = ` + strings.Repeat("a", 44) + `
ListenPort = invalid_port`, // 无效端口
	}

	for i, invalidConfig := range invalidConfigs {
		_, err := cm.ParseConfig(invalidConfig)
		if err == nil {
			t.Errorf("ParseConfig() should fail for invalid config %d", i)
		}
	}
}

// 基准测试
func BenchmarkConfigManager_GenerateConfig(b *testing.B) {
	cm, err := NewConfigManager("/tmp/test_configs_bench")
	if err != nil {
		b.Fatalf("Failed to create config manager: %v", err)
	}
	defer os.RemoveAll("/tmp/test_configs_bench")

	config, err := cm.CreateServerConfig("10.0.0.0/24", 51820)
	if err != nil {
		b.Fatalf("CreateServerConfig() failed: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := cm.GenerateConfig(config)
		if err != nil {
			b.Fatalf("GenerateConfig() failed: %v", err)
		}
	}
}

func BenchmarkConfigManager_ParseConfig(b *testing.B) {
	cm, err := NewConfigManager("/tmp/test_configs_bench_parse")
	if err != nil {
		b.Fatalf("Failed to create config manager: %v", err)
	}
	defer os.RemoveAll("/tmp/test_configs_bench_parse")

	config, err := cm.CreateServerConfig("10.0.0.0/24", 51820)
	if err != nil {
		b.Fatalf("CreateServerConfig() failed: %v", err)
	}

	configText, err := cm.GenerateConfig(config)
	if err != nil {
		b.Fatalf("GenerateConfig() failed: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := cm.ParseConfig(configText)
		if err != nil {
			b.Fatalf("ParseConfig() failed: %v", err)
		}
	}
}
