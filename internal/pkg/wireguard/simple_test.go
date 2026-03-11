//go:build linux

package wireguard

import (
	"fmt"
	"os"
	"testing"
)

func TestBasicFunctionality(t *testing.T) {
	// 创建临时目录
	keyDir := "/tmp/test_basic_keys"
	configDir := "/tmp/test_basic_configs"
	defer func() {
		os.RemoveAll(keyDir)
		os.RemoveAll(configDir)
	}()

	// 测试密钥管理器
	t.Run("KeyManager", func(t *testing.T) {
		keyManager, err := NewKeyManager(keyDir)
		if err != nil {
			t.Fatalf("Failed to create key manager: %v", err)
		}

		// 生成密钥对
		keyPair, err := keyManager.GenerateKeyPair()
		if err != nil {
			t.Fatalf("Failed to generate key pair: %v", err)
		}

		if keyPair == nil {
			t.Fatal("Generated key pair is nil")
		}

		if keyPair.PrivateKey == nil || keyPair.PublicKey == nil {
			t.Fatal("Generated key pair has nil keys")
		}

		if len(keyPair.PrivateKey.KeyString) == 0 {
			t.Error("Private key string is empty")
		}

		if len(keyPair.PublicKey.KeyString) == 0 {
			t.Error("Public key string is empty")
		}

		// 验证密钥
		err = keyManager.ValidatePrivateKey(keyPair.PrivateKey.KeyString)
		if err != nil {
			t.Errorf("Private key validation failed: %v", err)
		}

		err = keyManager.ValidatePublicKey(keyPair.PublicKey.KeyString)
		if err != nil {
			t.Errorf("Public key validation failed: %v", err)
		}
	})

	// 测试配置管理器
	t.Run("ConfigManager", func(t *testing.T) {
		configManager, err := NewConfigManager(configDir)
		if err != nil {
			t.Fatalf("Failed to create config manager: %v", err)
		}

		// 创建服务器配置
		serverConfig, err := configManager.CreateServerConfig("10.0.0.0/24", 51820)
		if err != nil {
			t.Fatalf("Failed to create server config: %v", err)
		}

		if serverConfig == nil {
			t.Fatal("Server config is nil")
		}

		if serverConfig.ListenPort != 51820 {
			t.Errorf("Server config port = %d, want 51820", serverConfig.ListenPort)
		}

		if len(serverConfig.Address) == 0 {
			t.Error("Server config address is empty")
		}

		if len(serverConfig.PrivateKey) == 0 {
			t.Error("Server config private key is empty")
		}

		// 创建客户端配置
		clientConfig, err := configManager.CreateClientConfig("192.168.1.1:51820", []string{"10.0.0.0/24"})
		if err != nil {
			t.Fatalf("Failed to create client config: %v", err)
		}

		if clientConfig == nil {
			t.Fatal("Client config is nil")
		}

		if len(clientConfig.Peers) != 1 {
			t.Errorf("Client config peers count = %d, want 1", len(clientConfig.Peers))
		}

		peer := clientConfig.Peers[0]
		if peer.Endpoint != "192.168.1.1:51820" {
			t.Errorf("Client peer endpoint = %s, want 192.168.1.1:51820", peer.Endpoint)
		}

		// 生成配置文件
		serverConfigText, err := configManager.GenerateConfig(serverConfig)
		if err != nil {
			t.Fatalf("Failed to generate server config: %v", err)
		}

		if len(serverConfigText) == 0 {
			t.Error("Generated server config is empty")
		}

		clientConfigText, err := configManager.GenerateConfig(clientConfig)
		if err != nil {
			t.Fatalf("Failed to generate client config: %v", err)
		}

		if len(clientConfigText) == 0 {
			t.Error("Generated client config is empty")
		}
	})

	// 测试集成
	t.Run("Integration", func(t *testing.T) {
		keyManager, err := NewKeyManager(keyDir)
		if err != nil {
			t.Fatalf("Failed to create key manager: %v", err)
		}

		configManager, err := NewConfigManager(configDir)
		if err != nil {
			t.Fatalf("Failed to create config manager: %v", err)
		}

		// 生成服务器密钥对
		serverKeyPair, err := keyManager.GenerateKeyPair()
		if err != nil {
			t.Fatalf("Failed to generate server key pair: %v", err)
		}

		// 生成客户端密钥对
		clientKeyPair, err := keyManager.GenerateKeyPair()
		if err != nil {
			t.Fatalf("Failed to generate client key pair: %v", err)
		}

		// 创建服务器配置
		serverConfig, err := configManager.CreateServerConfig("10.0.0.0/24", 51820)
		if err != nil {
			t.Fatalf("Failed to create server config: %v", err)
		}

		// 使用生成的密钥
		serverConfig.PrivateKey = serverKeyPair.PrivateKey.KeyString

		// 创建客户端配置
		clientConfig, err := configManager.CreateClientConfigForTesting("192.168.1.1:51820", []string{"10.0.0.0/24"})
		if err != nil {
			t.Fatalf("Failed to create client config: %v", err)
		}

		// 使用生成的密钥
		clientConfig.PrivateKey = clientKeyPair.PrivateKey.KeyString
		clientConfig.Peers[0].PublicKey = serverKeyPair.PublicKey.KeyString

		// 生成配置文件
		serverConfigText, err := configManager.GenerateConfig(serverConfig)
		if err != nil {
			t.Fatalf("Failed to generate server config: %v", err)
		}

		clientConfigText, err := configManager.GenerateConfig(clientConfig)
		if err != nil {
			t.Fatalf("Failed to generate client config: %v", err)
		}

		// 验证配置文件包含预期内容
		if len(serverConfigText) == 0 || len(clientConfigText) == 0 {
			t.Error("Generated config files are empty")
		}

		// 验证配置文件包含密钥
		if !containsString(serverConfigText, serverKeyPair.PrivateKey.KeyString) {
			t.Error("Server config does not contain private key")
		}

		if !containsString(clientConfigText, clientKeyPair.PrivateKey.KeyString) {
			t.Error("Client config does not contain private key")
		}

		if !containsString(clientConfigText, serverKeyPair.PublicKey.KeyString) {
			t.Error("Client config does not contain server public key")
		}

		t.Log("Basic integration test passed!")
	})
}

func TestAPIUsage(t *testing.T) {
	// 演示如何使用新的API
	testDir := "/tmp/test_api_usage"
	defer os.RemoveAll(testDir)

	// 第一步：创建管理器
	keyManager, err := NewKeyManager(testDir + "/keys")
	if err != nil {
		t.Fatalf("Failed to create key manager: %v", err)
	}

	configManager, err := NewConfigManager(testDir + "/configs")
	if err != nil {
		t.Fatalf("Failed to create config manager: %v", err)
	}

	// 第二步：设置WireGuard服务器
	t.Log("Step 1: Setting up WireGuard server")

	// 生成服务器密钥对
	serverKeyPair, err := keyManager.GenerateKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate server key pair: %v", err)
	}

	// 创建服务器配置
	serverConfig, err := configManager.CreateServerConfig("10.0.0.0/24", 51820)
	if err != nil {
		t.Fatalf("Failed to create server config: %v", err)
	}

	serverConfig.PrivateKey = serverKeyPair.PrivateKey.KeyString
	serverConfig.Address = []string{"10.0.0.1/24"}

	t.Logf("Server public key: %s", serverKeyPair.PublicKey.KeyString[:16]+"...")

	// 第三步：添加客户端
	t.Log("Step 2: Adding clients")

	for i := 0; i < 3; i++ {
		clientName := fmt.Sprintf("client%d", i+1)
		clientIP := fmt.Sprintf("10.0.0.%d/32", i+2)

		// 生成客户端密钥对
		clientKeyPair, err := keyManager.GenerateKeyPair()
		if err != nil {
			t.Fatalf("Failed to generate %s key pair: %v", clientName, err)
		}

		// 创建客户端配置
		clientConfig, err := configManager.CreateClientConfigForTesting("server.example.com:51820", []string{"10.0.0.0/24"})
		if err != nil {
			t.Fatalf("Failed to create %s config: %v", clientName, err)
		}

		clientConfig.PrivateKey = clientKeyPair.PrivateKey.KeyString
		clientConfig.Address = []string{clientIP}
		clientConfig.Peers[0].PublicKey = serverKeyPair.PublicKey.KeyString

		// 将客户端添加为服务器的Peer
		clientPeer := &PeerConfig{
			PublicKey:           clientKeyPair.PublicKey.KeyString,
			AllowedIPs:          []string{clientIP},
			PersistentKeepalive: 25,
		}

		err = configManager.AddPeerToConfig(serverConfig, clientPeer)
		if err != nil {
			t.Fatalf("Failed to add %s to server config: %v", clientName, err)
		}

		t.Logf("Added %s with IP %s", clientName, clientIP)
	}

	// 第四步：生成最终配置
	t.Log("Step 3: Generating final configurations")

	serverConfigText, err := configManager.GenerateConfig(serverConfig)
	if err != nil {
		t.Fatalf("Failed to generate server config: %v", err)
	}

	t.Logf("Server config generated (%d bytes)", len(serverConfigText))

	if len(serverConfig.Peers) != 3 {
		t.Errorf("Server should have 3 peers, got %d", len(serverConfig.Peers))
	}

	// 验证生成的配置包含必要部分
	if !containsString(serverConfigText, "[Interface]") {
		t.Error("Server config missing [Interface] section")
	}

	if !containsString(serverConfigText, "[Peer]") {
		t.Error("Server config missing [Peer] section")
	}

	t.Log("API usage test completed successfully!")
}

// 辅助函数
func containsString(text, substr string) bool {
	return len(text) > 0 && len(substr) > 0 &&
		len(text) >= len(substr) &&
		findSubstring(text, substr)
}

func findSubstring(text, substr string) bool {
	if len(substr) > len(text) {
		return false
	}

	for i := 0; i <= len(text)-len(substr); i++ {
		if text[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
