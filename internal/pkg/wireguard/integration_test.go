//go:build linux

package wireguard

import (
	"os"
	"testing"
)

func TestKeyManagerAndConfigManager_Integration(t *testing.T) {
	keyDir := "/tmp/test_integration_keys"
	configDir := "/tmp/test_integration_configs"
	defer func() {
		os.RemoveAll(keyDir)
		os.RemoveAll(configDir)
	}()
	keyManager, err := NewKeyManager(keyDir)
	if err != nil {
		t.Fatalf("Failed to create key manager: %v", err)
	}
	configManager, err := NewConfigManager(configDir)
	if err != nil {
		t.Fatalf("Failed to create config manager: %v", err)
	}
	serverKeyPair, err := keyManager.GenerateKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate server key pair: %v", err)
	}
	clientKeyPair, err := keyManager.GenerateKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate client key pair: %v", err)
	}
	err = keyManager.StoreKeyPair("server", serverKeyPair)
	if err != nil {
		t.Fatalf("Failed to store server key pair: %v", err)
	}
	err = keyManager.StoreKeyPair("client", clientKeyPair)
	if err != nil {
		t.Fatalf("Failed to store client key pair: %v", err)
	}
	serverConfig, err := configManager.CreateServerConfig("10.0.0.0/24", 51820)
	if err != nil {
		t.Fatalf("Failed to create server config: %v", err)
	}
	serverConfig.PrivateKey = serverKeyPair.PrivateKey.KeyString
	clientConfig, err := configManager.CreateClientConfig("192.168.1.100:51820", []string{"10.0.0.0/24"})
	if err != nil {
		t.Fatalf("Failed to create client config: %v", err)
	}
	clientConfig.PrivateKey = clientKeyPair.PrivateKey.KeyString
	clientConfig.Peers[0].PublicKey = serverKeyPair.PublicKey.KeyString
	clientPeer := &PeerConfig{
		PublicKey:           clientKeyPair.PublicKey.KeyString,
		AllowedIPs:          []string{"10.0.0.2/32"},
		PersistentKeepalive: 25,
	}
	err = configManager.AddPeerToConfig(serverConfig, clientPeer)
	if err != nil {
		t.Fatalf("Failed to add client peer to server config: %v", err)
	}
	err = configManager.ValidateConfig(serverConfig)
	if err != nil {
		t.Errorf("Server config validation failed: %v", err)
	}
	err = configManager.ValidateConfig(clientConfig)
	if err != nil {
		t.Errorf("Client config validation failed: %v", err)
	}
	serverConfigText, err := configManager.GenerateConfig(serverConfig)
	if err != nil {
		t.Fatalf("Failed to generate server config: %v", err)
	}
	clientConfigText, err := configManager.GenerateConfig(clientConfig)
	if err != nil {
		t.Fatalf("Failed to generate client config: %v", err)
	}
	if len(serverConfigText) == 0 {
		t.Error("Server config text is empty")
	}
	if len(clientConfigText) == 0 {
		t.Error("Client config text is empty")
	}
	parsedServerConfig, err := configManager.ParseConfig(serverConfigText)
	if err != nil {
		t.Fatalf("Failed to parse server config: %v", err)
	}
	parsedClientConfig, err := configManager.ParseConfig(clientConfigText)
	if err != nil {
		t.Fatalf("Failed to parse client config: %v", err)
	}
	if parsedServerConfig.PrivateKey != serverConfig.PrivateKey {
		t.Error("Parsed server private key does not match original")
	}
	if parsedClientConfig.PrivateKey != clientConfig.PrivateKey {
		t.Error("Parsed client private key does not match original")
	}
	if len(parsedServerConfig.Peers) != len(serverConfig.Peers) {
		t.Errorf("Parsed server peer count = %d, want %d", len(parsedServerConfig.Peers), len(serverConfig.Peers))
	}
	if len(parsedClientConfig.Peers) != len(clientConfig.Peers) {
		t.Errorf("Parsed client peer count = %d, want %d", len(parsedClientConfig.Peers), len(clientConfig.Peers))
	}
	err = configManager.SaveConfig("server", serverConfig)
	if err != nil {
		t.Fatalf("Failed to save server config: %v", err)
	}
	err = configManager.SaveConfig("client", clientConfig)
	if err != nil {
		t.Fatalf("Failed to save client config: %v", err)
	}
	configs, err := configManager.ListConfigs()
	if err != nil {
		t.Fatalf("Failed to list configs: %v", err)
	}
	expectedConfigs := []string{"server", "client"}
	for _, expected := range expectedConfigs {
		found := false
		for _, config := range configs {
			if config == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Config '%s' not found in list", expected)
		}
	}
}
func TestFullWorkflow_ServerClientSetup(t *testing.T) {
	testDir := "/tmp/test_full_workflow"
	keyDir := testDir + "/keys"
	configDir := testDir + "/configs"
	defer os.RemoveAll(testDir)
	keyManager, err := NewKeyManager(keyDir)
	if err != nil {
		t.Fatalf("Failed to create key manager: %v", err)
	}
	configManager, err := NewConfigManager(configDir)
	if err != nil {
		t.Fatalf("Failed to create config manager: %v", err)
	}
	t.Log("Setting up WireGuard server...")
	serverKeyPair, err := keyManager.GenerateKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate server key pair: %v", err)
	}
	serverConfig, err := configManager.CreateServerConfig("10.0.0.0/24", 51820)
	if err != nil {
		t.Fatalf("Failed to create server config: %v", err)
	}
	serverConfig.PrivateKey = serverKeyPair.PrivateKey.KeyString
	serverConfig.Address = []string{"10.0.0.1/24"}
	err = configManager.ValidateConfig(serverConfig)
	if err != nil {
		t.Fatalf("Server config validation failed: %v", err)
	}
	t.Log("Setting up WireGuard clients...")
	clients := []struct {
		name string
		ip   string
	}{
		{"client1", "10.0.0.2/32"},
		{"client2", "10.0.0.3/32"},
		{"client3", "10.0.0.4/32"},
	}
	clientConfigs := make([]*DeviceConfig, len(clients))
	for i, client := range clients {
		clientKeyPair, err := keyManager.GenerateKeyPair()
		if err != nil {
			t.Fatalf("Failed to generate %s key pair: %v", client.name, err)
		}
		err = keyManager.StoreKeyPair(client.name, clientKeyPair)
		if err != nil {
			t.Fatalf("Failed to store %s key pair: %v", client.name, err)
		}
		clientConfig, err := configManager.CreateClientConfig("server.example.com:51820", []string{"10.0.0.0/24"})
		if err != nil {
			t.Fatalf("Failed to create %s config: %v", client.name, err)
		}
		clientConfig.PrivateKey = clientKeyPair.PrivateKey.KeyString
		clientConfig.Address = []string{client.ip}
		clientConfig.Peers[0].PublicKey = serverKeyPair.PublicKey.KeyString
		err = configManager.ValidateConfig(clientConfig)
		if err != nil {
			t.Fatalf("%s config validation failed: %v", client.name, err)
		}
		clientConfigs[i] = clientConfig
		clientPeer := &PeerConfig{
			PublicKey:           clientKeyPair.PublicKey.KeyString,
			AllowedIPs:          []string{client.ip},
			PersistentKeepalive: 25,
		}
		err = configManager.AddPeerToConfig(serverConfig, clientPeer)
		if err != nil {
			t.Fatalf("Failed to add %s peer to server config: %v", client.name, err)
		}
		err = configManager.SaveConfig(client.name, clientConfig)
		if err != nil {
			t.Fatalf("Failed to save %s config: %v", client.name, err)
		}
	}
	err = configManager.SaveConfig("server", serverConfig)
	if err != nil {
		t.Fatalf("Failed to save server config: %v", err)
	}
	t.Log("Validating network setup...")
	if len(serverConfig.Peers) != len(clients) {
		t.Errorf("Server peer count = %d, want %d", len(serverConfig.Peers), len(clients))
	}
	for i, client := range clients {
		config := clientConfigs[i]
		if len(config.Peers) != 1 {
			t.Errorf("%s peer count = %d, want 1", client.name, len(config.Peers))
		}
		if config.Peers[0].PublicKey != serverKeyPair.PublicKey.KeyString {
			t.Errorf("%s points to wrong server public key", client.name)
		}
		if len(config.Address) != 1 || config.Address[0] != client.ip {
			t.Errorf("%s has wrong IP address: %v, want %s", client.name, config.Address, client.ip)
		}
	}
	t.Log("Generating configuration files...")
	serverConfigText, err := configManager.GenerateConfig(serverConfig)
	if err != nil {
		t.Fatalf("Failed to generate server config text: %v", err)
	}
	if len(serverConfigText) == 0 {
		t.Error("Server config text is empty")
	}
	for _, client := range clients {
		var peerPublicKey string
		for _, peer := range serverConfig.Peers {
			for _, allowedIP := range peer.AllowedIPs {
				if allowedIP == client.ip {
					peerPublicKey = peer.PublicKey
					break
				}
			}
			if peerPublicKey != "" {
				break
			}
		}
		if peerPublicKey == "" {
			t.Errorf("Server config missing peer for %s", client.name)
		}
	}
	for i, client := range clients {
		clientConfigText, err := configManager.GenerateConfig(clientConfigs[i])
		if err != nil {
			t.Fatalf("Failed to generate %s config text: %v", client.name, err)
		}
		if len(clientConfigText) == 0 {
			t.Errorf("%s config text is empty", client.name)
		}
		parsedConfig, err := configManager.ParseConfig(clientConfigText)
		if err != nil {
			t.Fatalf("Failed to parse %s config: %v", client.name, err)
		}
		if parsedConfig.PrivateKey != clientConfigs[i].PrivateKey {
			t.Errorf("%s parsed private key mismatch", client.name)
		}
	}
	t.Log("Full workflow test completed successfully!")
}
func TestConcurrentOperations(t *testing.T) {
	testDir := "/tmp/test_concurrent"
	keyDir := testDir + "/keys"
	configDir := testDir + "/configs"
	defer os.RemoveAll(testDir)
	keyManager, err := NewKeyManager(keyDir)
	if err != nil {
		t.Fatalf("Failed to create key manager: %v", err)
	}
	configManager, err := NewConfigManager(configDir)
	if err != nil {
		t.Fatalf("Failed to create config manager: %v", err)
	}
	const numWorkers = 10
	type result struct {
		id      int
		keyPair *KeyPair
		config  *DeviceConfig
		err     error
	}
	results := make(chan result, numWorkers)
	for i := 0; i < numWorkers; i++ {
		go func(id int) {
			keyPair, err := keyManager.GenerateKeyPair()
			if err != nil {
				results <- result{id: id, err: err}
				return
			}
			config, err := configManager.CreateServerConfig("10.0.0.0/24", 51820+id)
			if err != nil {
				results <- result{id: id, err: err}
				return
			}
			config.PrivateKey = keyPair.PrivateKey.KeyString
			results <- result{id: id, keyPair: keyPair, config: config}
		}(i)
	}
	var keyPairs []*KeyPair
	var configs []*DeviceConfig
	for i := 0; i < numWorkers; i++ {
		result := <-results
		if result.err != nil {
			t.Errorf("Worker %d failed: %v", result.id, result.err)
			continue
		}
		keyPairs = append(keyPairs, result.keyPair)
		configs = append(configs, result.config)
	}
	for i := 0; i < len(keyPairs); i++ {
		for j := i + 1; j < len(keyPairs); j++ {
			if keyPairs[i].PrivateKey.KeyString == keyPairs[j].PrivateKey.KeyString {
				t.Errorf("Duplicate private key generated: worker %d and %d", i, j)
			}
			if keyPairs[i].PublicKey.KeyString == keyPairs[j].PublicKey.KeyString {
				t.Errorf("Duplicate public key generated: worker %d and %d", i, j)
			}
		}
	}
	for i, config := range configs {
		err := configManager.ValidateConfig(config)
		if err != nil {
			t.Errorf("Config %d validation failed: %v", i, err)
		}
	}
}
func TestErrorHandling(t *testing.T) {
	testDir := "/tmp/test_error_handling"
	defer os.RemoveAll(testDir)
	if err := os.MkdirAll(testDir, 0000); err != nil {
		t.Fatalf("Failed to create test directory: %v", err)
	}
	_, err := NewKeyManager(testDir + "/keys")
	if err != nil {
		t.Logf("Expected error for invalid permissions: %v", err)
	}
	if err := os.Chmod(testDir, 0755); err != nil {
		t.Fatalf("Failed to restore permissions: %v", err)
	}
	keyManager, err := NewKeyManager(testDir + "/keys")
	if err != nil {
		t.Fatalf("Failed to create key manager: %v", err)
	}
	configManager, err := NewConfigManager(testDir + "/configs")
	if err != nil {
		t.Fatalf("Failed to create config manager: %v", err)
	}
	errorTests := []struct {
		name string
		test func() error
	}{
		{
			name: "invalid private key validation",
			test: func() error {
				return keyManager.ValidatePrivateKey("invalid_key")
			},
		},
		{
			name: "invalid public key validation",
			test: func() error {
				return keyManager.ValidatePublicKey("invalid_key")
			},
		},
		{
			name: "invalid network in server config",
			test: func() error {
				_, err := configManager.CreateServerConfig("invalid_network", 51820)
				return err
			},
		},
		{
			name: "invalid endpoint in client config",
			test: func() error {
				_, err := configManager.CreateClientConfig("invalid_endpoint", []string{"10.0.0.0/24"})
				return err
			},
		},
		{
			name: "load non-existent key pair",
			test: func() error {
				_, err := keyManager.LoadKeyPair("non_existent")
				return err
			},
		},
		{
			name: "load non-existent config",
			test: func() error {
				_, err := configManager.LoadConfig("non_existent")
				return err
			},
		},
	}
	for _, tt := range errorTests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.test()
			if err == nil {
				t.Errorf("Expected error for %s, but got nil", tt.name)
			}
		})
	}
}
func BenchmarkFullWorkflow(b *testing.B) {
	testDir := "/tmp/bench_full_workflow"
	defer os.RemoveAll(testDir)
	keyManager, err := NewKeyManager(testDir + "/keys")
	if err != nil {
		b.Fatalf("Failed to create key manager: %v", err)
	}
	configManager, err := NewConfigManager(testDir + "/configs")
	if err != nil {
		b.Fatalf("Failed to create config manager: %v", err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		keyPair, err := keyManager.GenerateKeyPair()
		if err != nil {
			b.Fatalf("GenerateKeyPair failed: %v", err)
		}
		config, err := configManager.CreateServerConfig("10.0.0.0/24", 51820)
		if err != nil {
			b.Fatalf("CreateServerConfig failed: %v", err)
		}
		config.PrivateKey = keyPair.PrivateKey.KeyString
		_, err = configManager.GenerateConfig(config)
		if err != nil {
			b.Fatalf("GenerateConfig failed: %v", err)
		}
	}
}
