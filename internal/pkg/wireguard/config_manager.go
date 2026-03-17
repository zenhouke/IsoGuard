//go:build linux

package wireguard

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/patrickmn/go-cache"
)

type configManager struct {
	configDir string
	cache     *cache.Cache
	validator *validator.Validate
	mu        sync.RWMutex
}

func NewConfigManager(configDir string) (ConfigManager, error) {
	if configDir != "" {
		if err := os.MkdirAll(configDir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create config directory: %w", err)
		}
	}
	return &configManager{
		configDir: configDir,
		cache:     cache.New(30*time.Minute, 10*time.Minute),
		validator: validator.New(),
	}, nil
}
func (cm *configManager) GenerateConfig(config *DeviceConfig) (string, error) {
	if config == nil {
		return "", fmt.Errorf("config cannot be nil")
	}
	if config.PrivateKey == "" {
		return "", fmt.Errorf("private key is required")
	}
	if !IsValidKeyFormat(config.PrivateKey) {
		return "", fmt.Errorf("invalid private key format")
	}
	if config.ListenPort < 0 || config.ListenPort > 65535 {
		return "", fmt.Errorf("listen port must be between 0 and 65535, got %d", config.ListenPort)
	}
	for _, addr := range config.Address {
		if addr == "" {
			return "", fmt.Errorf("address cannot be empty")
		}
		if _, _, err := net.ParseCIDR(addr); err != nil {
			if ip := net.ParseIP(addr); ip == nil {
				return "", fmt.Errorf("invalid address %s: %w", addr, err)
			}
		}
	}
	for _, dns := range config.DNS {
		if dns == "" {
			return "", fmt.Errorf("DNS server cannot be empty")
		}
		if net.ParseIP(dns) == nil {
			return "", fmt.Errorf("invalid DNS server %s", dns)
		}
	}
	if config.MTU != 0 && (config.MTU < 68 || config.MTU > 65535) {
		return "", fmt.Errorf("MTU must be between 68 and 65535, got %d", config.MTU)
	}
	if config.Table < 0 || config.Table > 2147483647 {
		return "", fmt.Errorf("table must be between 0 and 2147483647, got %d", config.Table)
	}
	for i, peer := range config.Peers {
		if err := cm.ValidatePeerForGeneration(peer); err != nil {
			return "", fmt.Errorf("peer %d validation failed: %w", i, err)
		}
	}
	var sb strings.Builder
	sb.WriteString("[Interface]\n")
	sb.WriteString(fmt.Sprintf("PrivateKey = %s\n", config.PrivateKey))
	if len(config.Address) > 0 {
		sb.WriteString(fmt.Sprintf("Address = %s\n", strings.Join(config.Address, ", ")))
	}
	if config.ListenPort > 0 {
		sb.WriteString(fmt.Sprintf("ListenPort = %d\n", config.ListenPort))
	}
	if len(config.DNS) > 0 {
		sb.WriteString(fmt.Sprintf("DNS = %s\n", strings.Join(config.DNS, ", ")))
	}
	if config.MTU > 0 {
		sb.WriteString(fmt.Sprintf("MTU = %d\n", config.MTU))
	}
	if config.Table > 0 {
		sb.WriteString(fmt.Sprintf("Table = %d\n", config.Table))
	}
	if config.PreUp != "" {
		sb.WriteString(fmt.Sprintf("PreUp = %s\n", config.PreUp))
	}
	if config.PostUp != "" {
		sb.WriteString(fmt.Sprintf("PostUp = %s\n", config.PostUp))
	}
	if config.PreDown != "" {
		sb.WriteString(fmt.Sprintf("PreDown = %s\n", config.PreDown))
	}
	if config.PostDown != "" {
		sb.WriteString(fmt.Sprintf("PostDown = %s\n", config.PostDown))
	}
	if config.SaveConfig {
		sb.WriteString("SaveConfig = true\n")
	}
	for _, peer := range config.Peers {
		if peer.PublicKey == "" {
			continue
		}
		sb.WriteString("\n[Peer]\n")
		sb.WriteString(fmt.Sprintf("PublicKey = %s\n", peer.PublicKey))
		if peer.PresharedKey != "" {
			sb.WriteString(fmt.Sprintf("PresharedKey = %s\n", peer.PresharedKey))
		}
		if len(peer.AllowedIPs) > 0 {
			sb.WriteString(fmt.Sprintf("AllowedIPs = %s\n", strings.Join(peer.AllowedIPs, ", ")))
		}
		if peer.Endpoint != "" {
			sb.WriteString(fmt.Sprintf("Endpoint = %s\n", peer.Endpoint))
		}
		if peer.PersistentKeepalive > 0 {
			sb.WriteString(fmt.Sprintf("PersistentKeepalive = %d\n", peer.PersistentKeepalive))
		}
	}
	return sb.String(), nil
}
func (cm *configManager) ParseConfig(configData string) (*DeviceConfig, error) {
	config := &DeviceConfig{
		Peers: make([]*PeerConfig, 0),
	}
	scanner := bufio.NewScanner(strings.NewReader(configData))
	var currentSection string
	var currentPeer *PeerConfig
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			currentSection = strings.ToLower(strings.Trim(line, "[]"))
			if currentSection == "peer" {
				currentPeer = &PeerConfig{
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				config.Peers = append(config.Peers, currentPeer)
			}
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		switch currentSection {
		case "interface":
			if err := cm.parseInterfaceField(config, key, value); err != nil {
				return nil, fmt.Errorf("failed to parse interface field %s: %w", key, err)
			}
		case "peer":
			if currentPeer != nil {
				if err := cm.parsePeerField(currentPeer, key, value); err != nil {
					return nil, fmt.Errorf("failed to parse peer field %s: %w", key, err)
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to scan config: %w", err)
	}
	if err := cm.ValidateConfig(config); err != nil {
		return nil, fmt.Errorf("parsed config validation failed: %w", err)
	}
	return config, nil
}
func (cm *configManager) parseInterfaceField(config *DeviceConfig, key, value string) error {
	switch strings.ToLower(key) {
	case "privatekey":
		config.PrivateKey = value
	case "address":
		config.Address = cm.parseCommaSeparatedValues(value)
	case "listenport":
		port, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("invalid listen port: %w", err)
		}
		config.ListenPort = port
	case "dns":
		config.DNS = cm.parseCommaSeparatedValues(value)
	case "mtu":
		mtu, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("invalid MTU: %w", err)
		}
		config.MTU = mtu
	case "table":
		table, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("invalid table: %w", err)
		}
		config.Table = table
	case "preup":
		config.PreUp = value
	case "postup":
		config.PostUp = value
	case "predown":
		config.PreDown = value
	case "postdown":
		config.PostDown = value
	case "saveconfig":
		config.SaveConfig = strings.ToLower(value) == "true"
	}
	return nil
}
func (cm *configManager) parsePeerField(peer *PeerConfig, key, value string) error {
	switch strings.ToLower(key) {
	case "publickey":
		peer.PublicKey = value
	case "presharedkey":
		peer.PresharedKey = value
	case "allowedips":
		peer.AllowedIPs = cm.parseCommaSeparatedValues(value)
	case "endpoint":
		peer.Endpoint = value
	case "persistentkeepalive":
		keepalive, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("invalid persistent keepalive: %w", err)
		}
		peer.PersistentKeepalive = keepalive
	}
	return nil
}
func (cm *configManager) parseCommaSeparatedValues(value string) []string {
	var result []string
	for _, v := range strings.Split(value, ",") {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
func (cm *configManager) ValidateConfig(config *DeviceConfig) error {
	if config == nil {
		return fmt.Errorf("config cannot be nil")
	}
	if err := cm.validator.Struct(config); err != nil {
		return fmt.Errorf("config validation failed: %w", err)
	}
	if config.PrivateKey == "" {
		return fmt.Errorf("private key is required")
	}
	if !IsValidKeyFormat(config.PrivateKey) {
		return fmt.Errorf("invalid private key format")
	}
	if config.ListenPort < 0 || config.ListenPort > 65535 {
		return fmt.Errorf("listen port must be between 0 and 65535, got %d", config.ListenPort)
	}
	for _, addr := range config.Address {
		if addr == "" {
			return fmt.Errorf("address cannot be empty")
		}
		if _, _, err := net.ParseCIDR(addr); err != nil {
			if ip := net.ParseIP(addr); ip == nil {
				return fmt.Errorf("invalid address %s: %w", addr, err)
			}
		}
	}
	for _, dns := range config.DNS {
		if dns == "" {
			return fmt.Errorf("DNS server cannot be empty")
		}
		if net.ParseIP(dns) == nil {
			return fmt.Errorf("invalid DNS server %s", dns)
		}
	}
	if config.MTU != 0 && (config.MTU < 68 || config.MTU > 65535) {
		return fmt.Errorf("MTU must be between 68 and 65535, got %d", config.MTU)
	}
	if config.Table < 0 || config.Table > 2147483647 {
		return fmt.Errorf("table must be between 0 and 2147483647, got %d", config.Table)
	}
	publicKeys := make(map[string]bool)
	for i, peer := range config.Peers {
		if err := cm.ValidatePeer(peer); err != nil {
			return fmt.Errorf("peer %d validation failed: %w", i, err)
		}
		if publicKeys[peer.PublicKey] {
			return fmt.Errorf("duplicate public key: %s", peer.PublicKey)
		}
		publicKeys[peer.PublicKey] = true
	}
	return nil
}
func (cm *configManager) ValidatePeer(peer *PeerConfig) error {
	if peer == nil {
		return fmt.Errorf("peer cannot be nil")
	}
	if peer.PublicKey == "" {
		return fmt.Errorf("peer public key is required")
	}
	if !IsValidKeyFormat(peer.PublicKey) {
		return fmt.Errorf("invalid peer public key format")
	}
	if err := ValidatePresharedKey(peer.PresharedKey); err != nil {
		return fmt.Errorf("invalid preshared key: %w", err)
	}
	for _, allowedIP := range peer.AllowedIPs {
		if allowedIP == "" {
			return fmt.Errorf("allowed IP cannot be empty")
		}
		if _, _, err := net.ParseCIDR(allowedIP); err != nil {
			if ip := net.ParseIP(allowedIP); ip == nil {
				return fmt.Errorf("invalid allowed IP %s: %w", allowedIP, err)
			}
		}
	}
	if peer.Endpoint != "" {
		host, port, err := net.SplitHostPort(peer.Endpoint)
		if err != nil {
			return fmt.Errorf("invalid endpoint format %s: %w", peer.Endpoint, err)
		}
		if net.ParseIP(host) == nil {
			if len(host) == 0 || len(host) > 253 {
				return fmt.Errorf("invalid endpoint host %s", host)
			}
		}
		if portNum, err := strconv.Atoi(port); err != nil || portNum < 1 || portNum > 65535 {
			return fmt.Errorf("invalid endpoint port %s", port)
		}
	}
	if peer.PersistentKeepalive < 0 || peer.PersistentKeepalive > 65535 {
		return fmt.Errorf("persistent keepalive must be between 0 and 65535, got %d", peer.PersistentKeepalive)
	}
	return nil
}
func (cm *configManager) ValidatePeerForGeneration(peer *PeerConfig) error {
	if peer == nil {
		return fmt.Errorf("peer cannot be nil")
	}
	if peer.PublicKey != "" && !IsValidKeyFormat(peer.PublicKey) {
		return fmt.Errorf("invalid peer public key format")
	}
	if err := ValidatePresharedKey(peer.PresharedKey); err != nil {
		return fmt.Errorf("invalid preshared key: %w", err)
	}
	for _, allowedIP := range peer.AllowedIPs {
		if allowedIP == "" {
			return fmt.Errorf("allowed IP cannot be empty")
		}
		if _, _, err := net.ParseCIDR(allowedIP); err != nil {
			if ip := net.ParseIP(allowedIP); ip == nil {
				return fmt.Errorf("invalid allowed IP %s: %w", allowedIP, err)
			}
		}
	}
	if peer.Endpoint != "" {
		host, port, err := net.SplitHostPort(peer.Endpoint)
		if err != nil {
			return fmt.Errorf("invalid endpoint format %s: %w", peer.Endpoint, err)
		}
		if net.ParseIP(host) == nil {
			if len(host) == 0 || len(host) > 253 {
				return fmt.Errorf("invalid endpoint host %s", host)
			}
		}
		if portNum, err := strconv.Atoi(port); err != nil || portNum < 1 || portNum > 65535 {
			return fmt.Errorf("invalid endpoint port %s", port)
		}
	}
	if peer.PersistentKeepalive < 0 || peer.PersistentKeepalive > 65535 {
		return fmt.Errorf("persistent keepalive must be between 0 and 65535, got %d", peer.PersistentKeepalive)
	}
	return nil
}
func (cm *configManager) CreateServerConfig(network string, port int) (*DeviceConfig, error) {
	if port == 0 {
		return nil, fmt.Errorf("port cannot be 0")
	}
	keyManager, err := NewKeyManager("")
	if err != nil {
		return nil, fmt.Errorf("failed to create key manager: %w", err)
	}
	keyPair, err := keyManager.GenerateKeyPair()
	if err != nil {
		return nil, fmt.Errorf("failed to generate key pair: %w", err)
	}
	_, ipNet, err := net.ParseCIDR(network)
	if err != nil {
		return nil, fmt.Errorf("invalid network: %w", err)
	}
	serverIP := make(net.IP, len(ipNet.IP))
	copy(serverIP, ipNet.IP)
	serverIP[len(serverIP)-1]++
	ones, _ := ipNet.Mask.Size()
	serverAddr := fmt.Sprintf("%s/%d", serverIP.String(), ones)
	config := &DeviceConfig{
		Name:       "wg-server",
		PrivateKey: keyPair.PrivateKey.KeyString,
		PublicKey:  keyPair.PublicKey.KeyString,
		ListenPort: port,
		Address:    []string{serverAddr},
		MTU:        DefaultMTU,
		PostUp:     "iptables -A FORWARD -i %i -j ACCEPT; iptables -t nat -A POSTROUTING -o eth0 -j MASQUERADE",
		PostDown:   "iptables -D FORWARD -i %i -j ACCEPT; iptables -t nat -D POSTROUTING -o eth0 -j MASQUERADE",
		Peers:      make([]*PeerConfig, 0),
	}
	return config, nil
}
func (cm *configManager) CreateClientConfig(serverEndpoint string, allowedIPs []string) (*DeviceConfig, error) {
	if serverEndpoint == "" {
		return nil, fmt.Errorf("server endpoint cannot be empty")
	}
	if _, _, err := net.SplitHostPort(serverEndpoint); err != nil {
		return nil, fmt.Errorf("invalid server endpoint: %w", err)
	}
	if len(allowedIPs) == 0 {
		return nil, fmt.Errorf("allowed IPs cannot be empty")
	}
	for _, allowedIP := range allowedIPs {
		if _, _, err := net.ParseCIDR(allowedIP); err != nil {
			if ip := net.ParseIP(allowedIP); ip == nil {
				return nil, fmt.Errorf("invalid allowed IP %s: %w", allowedIP, err)
			}
		}
	}
	keyManager, err := NewKeyManager("")
	if err != nil {
		return nil, fmt.Errorf("failed to create key manager: %w", err)
	}
	keyPair, err := keyManager.GenerateKeyPair()
	if err != nil {
		return nil, fmt.Errorf("failed to generate key pair: %w", err)
	}
	config := &DeviceConfig{
		Name:       "wg-client",
		PrivateKey: keyPair.PrivateKey.KeyString,
		PublicKey:  keyPair.PublicKey.KeyString,
		MTU:        DefaultMTU,
		Peers: []*PeerConfig{
			{
				PublicKey:           "",
				AllowedIPs:          allowedIPs,
				Endpoint:            serverEndpoint,
				PersistentKeepalive: 25,
				CreatedAt:           time.Now(),
				UpdatedAt:           time.Now(),
			},
		},
	}
	return config, nil
}
func (cm *configManager) CreateClientConfigWithDefaults(serverEndpoint string) (*DeviceConfig, error) {
	return cm.CreateClientConfig(serverEndpoint, []string{"0.0.0.0/0"})
}
func (cm *configManager) CreateClientConfigForTesting(serverEndpoint string, allowedIPs []string) (*DeviceConfig, error) {
	config, err := cm.CreateClientConfig(serverEndpoint, allowedIPs)
	if err != nil {
		return nil, err
	}
	keyManager, err := NewKeyManager("")
	if err != nil {
		return nil, fmt.Errorf("failed to create key manager for server key: %w", err)
	}
	serverKeyPair, err := keyManager.GenerateKeyPair()
	if err != nil {
		return nil, fmt.Errorf("failed to generate server key pair: %w", err)
	}
	if len(config.Peers) > 0 {
		config.Peers[0].PublicKey = serverKeyPair.PublicKey.KeyString
	}
	return config, nil
}
func (cm *configManager) SaveConfig(name string, config *DeviceConfig) error {
	if cm.configDir == "" {
		return fmt.Errorf("config directory not configured")
	}
	if err := cm.ValidateConfig(config); err != nil {
		return fmt.Errorf("config validation failed: %w", err)
	}
	cm.mu.Lock()
	defer cm.mu.Unlock()
	configPath := filepath.Join(cm.configDir, fmt.Sprintf("%s.conf", name))
	configData, err := cm.GenerateConfig(config)
	if err != nil {
		return fmt.Errorf("failed to generate config: %w", err)
	}
	if err := os.WriteFile(configPath, []byte(configData), 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}
	cm.cache.Set(name, config, cache.DefaultExpiration)
	return nil
}
func (cm *configManager) LoadConfig(name string) (*DeviceConfig, error) {
	if cm.configDir == "" {
		return nil, fmt.Errorf("config directory not configured")
	}
	if cached, found := cm.cache.Get(name); found {
		if config, ok := cached.(*DeviceConfig); ok {
			return config, nil
		}
	}
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	configPath := filepath.Join(cm.configDir, fmt.Sprintf("%s.conf", name))
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}
	config, err := cm.ParseConfig(string(data))
	if err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}
	cm.cache.Set(name, config, cache.DefaultExpiration)
	return config, nil
}
func (cm *configManager) DeleteConfig(name string) error {
	if cm.configDir == "" {
		return fmt.Errorf("config directory not configured")
	}
	cm.mu.Lock()
	defer cm.mu.Unlock()
	configPath := filepath.Join(cm.configDir, fmt.Sprintf("%s.conf", name))
	if err := os.Remove(configPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete config file: %w", err)
	}
	cm.cache.Delete(name)
	return nil
}
func (cm *configManager) ListConfigs() ([]string, error) {
	if cm.configDir == "" {
		return nil, fmt.Errorf("config directory not configured")
	}
	files, err := os.ReadDir(cm.configDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read config directory: %w", err)
	}
	var configs []string
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".conf") {
			name := strings.TrimSuffix(file.Name(), ".conf")
			configs = append(configs, name)
		}
	}
	return configs, nil
}
func (cm *configManager) AddPeerToConfig(config *DeviceConfig, peer *PeerConfig) error {
	if err := cm.ValidatePeer(peer); err != nil {
		return fmt.Errorf("invalid peer: %w", err)
	}
	for _, existingPeer := range config.Peers {
		if existingPeer.PublicKey == peer.PublicKey {
			return fmt.Errorf("peer with public key %s already exists", peer.PublicKey)
		}
	}
	peer.CreatedAt = time.Now()
	peer.UpdatedAt = time.Now()
	config.Peers = append(config.Peers, peer)
	return nil
}
func (cm *configManager) RemovePeerFromConfig(config *DeviceConfig, publicKey string) error {
	for i, peer := range config.Peers {
		if peer.PublicKey == publicKey {
			config.Peers = append(config.Peers[:i], config.Peers[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("peer with public key %s not found", publicKey)
}
func (cm *configManager) UpdatePeerInConfig(config *DeviceConfig, peer *PeerConfig) error {
	if err := cm.ValidatePeer(peer); err != nil {
		return fmt.Errorf("invalid peer: %w", err)
	}
	for i, existingPeer := range config.Peers {
		if existingPeer.PublicKey == peer.PublicKey {
			peer.CreatedAt = existingPeer.CreatedAt
			peer.UpdatedAt = time.Now()
			config.Peers[i] = peer
			return nil
		}
	}
	return fmt.Errorf("peer with public key %s not found", peer.PublicKey)
}
func (cm *configManager) SetServerPublicKey(config *DeviceConfig, serverPublicKey string) error {
	if config == nil {
		return fmt.Errorf("config cannot be nil")
	}
	if serverPublicKey == "" {
		return fmt.Errorf("server public key cannot be empty")
	}
	if !IsValidKeyFormat(serverPublicKey) {
		return fmt.Errorf("invalid server public key format")
	}
	for _, peer := range config.Peers {
		if peer.PublicKey == "" {
			peer.PublicKey = serverPublicKey
			peer.UpdatedAt = time.Now()
			return nil
		}
	}
	return fmt.Errorf("no peer found that needs server public key")
}
