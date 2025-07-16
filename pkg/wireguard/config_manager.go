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

// configManager 配置管理器实现
type configManager struct {
	configDir string
	cache     *cache.Cache
	validator *validator.Validate
	mu        sync.RWMutex
}

// NewConfigManager 创建新的配置管理器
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

// GenerateConfig 生成WireGuard配置文件内容
func (cm *configManager) GenerateConfig(config *DeviceConfig) (string, error) {
	// 单独验证基本配置（不验证peers）
	if config == nil {
		return "", fmt.Errorf("config cannot be nil")
	}

	// 验证私钥
	if config.PrivateKey == "" {
		return "", fmt.Errorf("private key is required")
	}

	if !IsValidKeyFormat(config.PrivateKey) {
		return "", fmt.Errorf("invalid private key format")
	}

	// 验证监听端口
	if config.ListenPort < 0 || config.ListenPort > 65535 {
		return "", fmt.Errorf("listen port must be between 0 and 65535, got %d", config.ListenPort)
	}

	// 验证地址
	for _, addr := range config.Address {
		if addr == "" {
			return "", fmt.Errorf("address cannot be empty")
		}
		if _, _, err := net.ParseCIDR(addr); err != nil {
			// 尝试解析为单个IP地址
			if ip := net.ParseIP(addr); ip == nil {
				return "", fmt.Errorf("invalid address %s: %w", addr, err)
			}
		}
	}

	// 验证DNS服务器
	for _, dns := range config.DNS {
		if dns == "" {
			return "", fmt.Errorf("DNS server cannot be empty")
		}
		if net.ParseIP(dns) == nil {
			return "", fmt.Errorf("invalid DNS server %s", dns)
		}
	}

	// 验证MTU
	if config.MTU != 0 && (config.MTU < 68 || config.MTU > 65535) {
		return "", fmt.Errorf("MTU must be between 68 and 65535, got %d", config.MTU)
	}

	// 验证table值
	if config.Table < 0 || config.Table > 2147483647 {
		return "", fmt.Errorf("table must be between 0 and 2147483647, got %d", config.Table)
	}

	// 验证Peers（使用生成专用的验证方法）
	for i, peer := range config.Peers {
		if err := cm.ValidatePeerForGeneration(peer); err != nil {
			return "", fmt.Errorf("peer %d validation failed: %w", i, err)
		}
	}

	var sb strings.Builder

	// [Interface] 部分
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

	// [Peer] 部分 - 跳过没有公钥的peer（模板peer）
	for _, peer := range config.Peers {
		// 跳过没有公钥的peer（这些是模板peer）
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

// ParseConfig 解析WireGuard配置文件内容
func (cm *configManager) ParseConfig(configData string) (*DeviceConfig, error) {
	config := &DeviceConfig{
		Peers: make([]*PeerConfig, 0),
	}

	scanner := bufio.NewScanner(strings.NewReader(configData))
	var currentSection string
	var currentPeer *PeerConfig

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// 跳过空行和注释
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// 检查是否是节标题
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

		// 解析键值对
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

	// 验证解析后的配置
	if err := cm.ValidateConfig(config); err != nil {
		return nil, fmt.Errorf("parsed config validation failed: %w", err)
	}

	return config, nil
}

// parseInterfaceField 解析Interface节的字段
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

// parsePeerField 解析Peer节的字段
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

// parseCommaSeparatedValues 解析逗号分隔的值
func (cm *configManager) parseCommaSeparatedValues(value string) []string {
	var result []string
	for _, v := range strings.Split(value, ",") {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

// ValidateConfig 验证配置
func (cm *configManager) ValidateConfig(config *DeviceConfig) error {
	if config == nil {
		return fmt.Errorf("config cannot be nil")
	}

	// 使用validator进行基本验证
	if err := cm.validator.Struct(config); err != nil {
		return fmt.Errorf("config validation failed: %w", err)
	}

	// 验证私钥
	if config.PrivateKey == "" {
		return fmt.Errorf("private key is required")
	}

	if !IsValidKeyFormat(config.PrivateKey) {
		return fmt.Errorf("invalid private key format")
	}

	// 验证监听端口
	if config.ListenPort < 0 || config.ListenPort > 65535 {
		return fmt.Errorf("listen port must be between 0 and 65535, got %d", config.ListenPort)
	}

	// 验证地址
	for _, addr := range config.Address {
		if addr == "" {
			return fmt.Errorf("address cannot be empty")
		}
		if _, _, err := net.ParseCIDR(addr); err != nil {
			// 尝试解析为单个IP地址
			if ip := net.ParseIP(addr); ip == nil {
				return fmt.Errorf("invalid address %s: %w", addr, err)
			}
		}
	}

	// 验证DNS服务器
	for _, dns := range config.DNS {
		if dns == "" {
			return fmt.Errorf("DNS server cannot be empty")
		}
		if net.ParseIP(dns) == nil {
			return fmt.Errorf("invalid DNS server %s", dns)
		}
	}

	// 验证MTU
	if config.MTU != 0 && (config.MTU < 68 || config.MTU > 65535) {
		return fmt.Errorf("MTU must be between 68 and 65535, got %d", config.MTU)
	}

	// 验证table值
	if config.Table < 0 || config.Table > 2147483647 {
		return fmt.Errorf("table must be between 0 and 2147483647, got %d", config.Table)
	}

	// 验证Peers
	publicKeys := make(map[string]bool)
	for i, peer := range config.Peers {
		if err := cm.ValidatePeer(peer); err != nil {
			return fmt.Errorf("peer %d validation failed: %w", i, err)
		}

		// 检查公钥重复
		if publicKeys[peer.PublicKey] {
			return fmt.Errorf("duplicate public key: %s", peer.PublicKey)
		}
		publicKeys[peer.PublicKey] = true
	}

	return nil
}

// ValidatePeer 验证Peer配置
func (cm *configManager) ValidatePeer(peer *PeerConfig) error {
	if peer == nil {
		return fmt.Errorf("peer cannot be nil")
	}

	// 验证公钥
	if peer.PublicKey == "" {
		return fmt.Errorf("peer public key is required")
	}

	if !IsValidKeyFormat(peer.PublicKey) {
		return fmt.Errorf("invalid peer public key format")
	}

	// 验证预共享密钥
	if err := ValidatePresharedKey(peer.PresharedKey); err != nil {
		return fmt.Errorf("invalid preshared key: %w", err)
	}

	// 验证允许的IP
	for _, allowedIP := range peer.AllowedIPs {
		if allowedIP == "" {
			return fmt.Errorf("allowed IP cannot be empty")
		}
		if _, _, err := net.ParseCIDR(allowedIP); err != nil {
			// 尝试解析为单个IP地址
			if ip := net.ParseIP(allowedIP); ip == nil {
				return fmt.Errorf("invalid allowed IP %s: %w", allowedIP, err)
			}
		}
	}

	// 验证端点（可选）
	if peer.Endpoint != "" {
		host, port, err := net.SplitHostPort(peer.Endpoint)
		if err != nil {
			return fmt.Errorf("invalid endpoint format %s: %w", peer.Endpoint, err)
		}

		// 验证主机（IP或域名）
		if net.ParseIP(host) == nil {
			// 如果不是IP地址，进行基本的域名格式检查
			if len(host) == 0 || len(host) > 253 {
				return fmt.Errorf("invalid endpoint host %s", host)
			}
		}

		// 验证端口
		if portNum, err := strconv.Atoi(port); err != nil || portNum < 1 || portNum > 65535 {
			return fmt.Errorf("invalid endpoint port %s", port)
		}
	}

	// 验证持久性保持连接值
	if peer.PersistentKeepalive < 0 || peer.PersistentKeepalive > 65535 {
		return fmt.Errorf("persistent keepalive must be between 0 and 65535, got %d", peer.PersistentKeepalive)
	}

	return nil
}

// ValidatePeerForGeneration 验证用于生成配置的Peer（允许空公钥）
func (cm *configManager) ValidatePeerForGeneration(peer *PeerConfig) error {
	if peer == nil {
		return fmt.Errorf("peer cannot be nil")
	}

	// 对于生成配置，公钥可以为空（模板peer）
	if peer.PublicKey != "" && !IsValidKeyFormat(peer.PublicKey) {
		return fmt.Errorf("invalid peer public key format")
	}

	// 验证预共享密钥
	if err := ValidatePresharedKey(peer.PresharedKey); err != nil {
		return fmt.Errorf("invalid preshared key: %w", err)
	}

	// 验证允许的IP
	for _, allowedIP := range peer.AllowedIPs {
		if allowedIP == "" {
			return fmt.Errorf("allowed IP cannot be empty")
		}
		if _, _, err := net.ParseCIDR(allowedIP); err != nil {
			// 尝试解析为单个IP地址
			if ip := net.ParseIP(allowedIP); ip == nil {
				return fmt.Errorf("invalid allowed IP %s: %w", allowedIP, err)
			}
		}
	}

	// 验证端点（可选）
	if peer.Endpoint != "" {
		host, port, err := net.SplitHostPort(peer.Endpoint)
		if err != nil {
			return fmt.Errorf("invalid endpoint format %s: %w", peer.Endpoint, err)
		}

		// 验证主机（IP或域名）
		if net.ParseIP(host) == nil {
			// 如果不是IP地址，进行基本的域名格式检查
			if len(host) == 0 || len(host) > 253 {
				return fmt.Errorf("invalid endpoint host %s", host)
			}
		}

		// 验证端口
		if portNum, err := strconv.Atoi(port); err != nil || portNum < 1 || portNum > 65535 {
			return fmt.Errorf("invalid endpoint port %s", port)
		}
	}

	// 验证持久性保持连接值
	if peer.PersistentKeepalive < 0 || peer.PersistentKeepalive > 65535 {
		return fmt.Errorf("persistent keepalive must be between 0 and 65535, got %d", peer.PersistentKeepalive)
	}

	return nil
}

// CreateServerConfig 创建服务器配置模板
func (cm *configManager) CreateServerConfig(network string, port int) (*DeviceConfig, error) {
	// 生成密钥对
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

	// 解析网络地址
	_, ipNet, err := net.ParseCIDR(network)
	if err != nil {
		return nil, fmt.Errorf("invalid network: %w", err)
	}

	// 生成服务器地址（网络的第一个可用IP）
	serverIP := make(net.IP, len(ipNet.IP))
	copy(serverIP, ipNet.IP)
	serverIP[len(serverIP)-1]++ // 下一个IP地址

	// 获取原始网络的掩码长度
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

// CreateClientConfig 创建客户端配置模板
func (cm *configManager) CreateClientConfig(serverEndpoint string, allowedIPs []string) (*DeviceConfig, error) {
	// 验证输入参数
	if serverEndpoint == "" {
		return nil, fmt.Errorf("server endpoint cannot be empty")
	}

	// 验证服务器端点格式
	if _, _, err := net.SplitHostPort(serverEndpoint); err != nil {
		return nil, fmt.Errorf("invalid server endpoint: %w", err)
	}

	// 验证allowedIPs不能为空
	if len(allowedIPs) == 0 {
		return nil, fmt.Errorf("allowed IPs cannot be empty")
	}

	// 验证允许的IP
	for _, allowedIP := range allowedIPs {
		if _, _, err := net.ParseCIDR(allowedIP); err != nil {
			// 尝试解析为单个IP地址
			if ip := net.ParseIP(allowedIP); ip == nil {
				return nil, fmt.Errorf("invalid allowed IP %s: %w", allowedIP, err)
			}
		}
	}

	// 生成密钥对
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
				// 注意：实际使用时需要设置服务器的真实公钥
				PublicKey:           "", // 留空，需要用户手动设置服务器公钥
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

// CreateClientConfigWithDefaults 创建带默认允许IP的客户端配置模板
func (cm *configManager) CreateClientConfigWithDefaults(serverEndpoint string) (*DeviceConfig, error) {
	// 使用默认的允许IP（所有流量）
	return cm.CreateClientConfig(serverEndpoint, []string{"0.0.0.0/0"})
}

// CreateClientConfigForTesting 创建用于测试的客户端配置，包含有效的服务器公钥
func (cm *configManager) CreateClientConfigForTesting(serverEndpoint string, allowedIPs []string) (*DeviceConfig, error) {
	config, err := cm.CreateClientConfig(serverEndpoint, allowedIPs)
	if err != nil {
		return nil, err
	}

	// 为测试生成一个服务器密钥对
	keyManager, err := NewKeyManager("")
	if err != nil {
		return nil, fmt.Errorf("failed to create key manager for server key: %w", err)
	}

	serverKeyPair, err := keyManager.GenerateKeyPair()
	if err != nil {
		return nil, fmt.Errorf("failed to generate server key pair: %w", err)
	}

	// 设置服务器公钥
	if len(config.Peers) > 0 {
		config.Peers[0].PublicKey = serverKeyPair.PublicKey.KeyString
	}

	return config, nil
}

// SaveConfig 保存配置到文件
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

	// 生成配置内容
	configData, err := cm.GenerateConfig(config)
	if err != nil {
		return fmt.Errorf("failed to generate config: %w", err)
	}

	// 写入文件
	if err := os.WriteFile(configPath, []byte(configData), 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	// 更新缓存
	cm.cache.Set(name, config, cache.DefaultExpiration)

	return nil
}

// LoadConfig 从文件加载配置
func (cm *configManager) LoadConfig(name string) (*DeviceConfig, error) {
	if cm.configDir == "" {
		return nil, fmt.Errorf("config directory not configured")
	}

	// 先检查缓存
	if cached, found := cm.cache.Get(name); found {
		if config, ok := cached.(*DeviceConfig); ok {
			return config, nil
		}
	}

	cm.mu.RLock()
	defer cm.mu.RUnlock()

	configPath := filepath.Join(cm.configDir, fmt.Sprintf("%s.conf", name))

	// 读取文件
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// 解析配置
	config, err := cm.ParseConfig(string(data))
	if err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// 更新缓存
	cm.cache.Set(name, config, cache.DefaultExpiration)

	return config, nil
}

// DeleteConfig 删除配置文件
func (cm *configManager) DeleteConfig(name string) error {
	if cm.configDir == "" {
		return fmt.Errorf("config directory not configured")
	}

	cm.mu.Lock()
	defer cm.mu.Unlock()

	configPath := filepath.Join(cm.configDir, fmt.Sprintf("%s.conf", name))

	// 删除文件
	if err := os.Remove(configPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete config file: %w", err)
	}

	// 从缓存中删除
	cm.cache.Delete(name)

	return nil
}

// ListConfigs 列出所有配置文件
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

// AddPeerToConfig 向配置添加Peer
func (cm *configManager) AddPeerToConfig(config *DeviceConfig, peer *PeerConfig) error {
	if err := cm.ValidatePeer(peer); err != nil {
		return fmt.Errorf("invalid peer: %w", err)
	}

	// 检查公钥是否已存在
	for _, existingPeer := range config.Peers {
		if existingPeer.PublicKey == peer.PublicKey {
			return fmt.Errorf("peer with public key %s already exists", peer.PublicKey)
		}
	}

	// 设置时间戳
	peer.CreatedAt = time.Now()
	peer.UpdatedAt = time.Now()

	config.Peers = append(config.Peers, peer)
	return nil
}

// RemovePeerFromConfig 从配置中移除Peer
func (cm *configManager) RemovePeerFromConfig(config *DeviceConfig, publicKey string) error {
	for i, peer := range config.Peers {
		if peer.PublicKey == publicKey {
			config.Peers = append(config.Peers[:i], config.Peers[i+1:]...)
			return nil
		}
	}

	return fmt.Errorf("peer with public key %s not found", publicKey)
}

// UpdatePeerInConfig 更新配置中的Peer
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

// SetServerPublicKey 为客户端配置设置服务器公钥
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

	// 查找第一个没有公钥的peer（通常是服务器peer）
	for _, peer := range config.Peers {
		if peer.PublicKey == "" {
			peer.PublicKey = serverPublicKey
			peer.UpdatedAt = time.Now()
			return nil
		}
	}

	return fmt.Errorf("no peer found that needs server public key")
}
