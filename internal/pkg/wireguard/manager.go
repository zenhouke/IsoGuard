//go:build linux

package wireguard

import (
	"context"
	"fmt"
	"net"
	"sync"
	"time"

	"go.uber.org/zap"
	"golang.zx2c4.com/wireguard/wgctrl"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

// manager WireGuard管理器实现
type manager struct {
	// 子管理器
	keyManager       KeyManager
	configManager    ConfigManager
	networkManager   NetworkManager
	namespaceManager NamespaceManager

	// WireGuard控制器
	wgClient          *wgctrl.Client                 // 默认客户端（向后兼容）
	namespaceWgClient *NamespaceAwareWireGuardClient // 命名空间感知客户端

	// 设备管理
	devices   map[string]*Device
	devicesMu sync.RWMutex

	// 配置选项
	options *ManagerOptions

	// 事件和监控
	eventChan chan *Event
	stopChan  chan struct{}

	// 日志记录
	logger *zap.Logger

	// 状态管理
	running   bool
	runningMu sync.RWMutex
}

// NewManager 创建新的WireGuard管理器
func NewManager(options *ManagerOptions) (Manager, error) {
	if options == nil {
		options = &ManagerOptions{
			DefaultMTU:      DefaultMTU,
			MetricsInterval: DefaultMetricsInterval,
			EventBufferSize: DefaultEventBufferSize,
		}
	}

	// 确保关键配置项有合理的默认值
	if options.MetricsInterval <= 0 {
		options.MetricsInterval = DefaultMetricsInterval
	}
	if options.EventBufferSize <= 0 {
		options.EventBufferSize = DefaultEventBufferSize
	}

	// 初始化日志记录器
	logger, err := initLogger(options.LogLevel, options.LogFile)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize logger: %w", err)
	}

	// 创建WireGuard控制器
	wgClient, err := wgctrl.New()
	if err != nil {
		return nil, fmt.Errorf("failed to create WireGuard client: %w", err)
	}

	// 创建密钥管理器
	keyManager, err := NewKeyManager(options.KeyDir)
	if err != nil {
		return nil, fmt.Errorf("failed to create key manager: %w", err)
	}

	// 创建配置管理器
	configManager, err := NewConfigManager(options.ConfigDir)
	if err != nil {
		return nil, fmt.Errorf("failed to create config manager: %w", err)
	}

	// 创建网络管理器
	networkManager := NewNetworkManager()

	// 创建命名空间管理器
	namespaceManager := NewNamespaceManager(logger)

	// 将命名空间管理器注入到网络管理器中
	networkManager.SetNamespaceManager(namespaceManager)

	// 创建命名空间感知的 WireGuard 客户端
	namespaceWgClient := NewNamespaceAwareWireGuardClient(namespaceManager, logger)

	// 创建事件通道
	eventChan := make(chan *Event, options.EventBufferSize)

	m := &manager{
		keyManager:        keyManager,
		configManager:     configManager,
		networkManager:    networkManager,
		namespaceManager:  namespaceManager,
		wgClient:          wgClient,
		namespaceWgClient: namespaceWgClient,
		devices:           make(map[string]*Device),
		options:           options,
		eventChan:         eventChan,
		stopChan:          make(chan struct{}),
		logger:            logger,
	}

	return m, nil
}

// Start 启动管理器
func (m *manager) Start(ctx context.Context) error {
	m.runningMu.Lock()
	defer m.runningMu.Unlock()

	if m.running {
		return fmt.Errorf("manager is already running")
	}

	m.logger.Info("Starting WireGuard manager")

	// 发现现有的WireGuard设备
	if err := m.discoverExistingDevices(ctx); err != nil {
		m.logger.Error("Failed to discover existing devices", zap.Error(err))
		return fmt.Errorf("failed to discover existing devices: %w", err)
	}

	// 启动监控和事件处理
	if m.options.MetricsEnabled {
		go m.metricsCollector(ctx)
	}

	if m.options.EventsEnabled {
		go m.eventProcessor(ctx)
	}

	m.running = true
	m.publishEvent(EventDeviceCreated, "", "Manager started successfully", nil)

	m.logger.Info("WireGuard manager started successfully")
	return nil
}

// Stop 停止管理器
func (m *manager) Stop(ctx context.Context) error {
	m.runningMu.Lock()
	defer m.runningMu.Unlock()

	if !m.running {
		return fmt.Errorf("manager is not running")
	}

	m.logger.Info("Stopping WireGuard manager")

	// 停止所有设备
	m.devicesMu.Lock()
	for name, device := range m.devices {
		if err := m.stopDevice(ctx, device); err != nil {
			m.logger.Error("Failed to stop device", zap.String("device", name), zap.Error(err))
		}
	}
	m.devicesMu.Unlock()

	// 发送停止信号
	close(m.stopChan)

	m.running = false
	m.publishEvent(EventDeviceStopped, "", "Manager stopped successfully", nil)

	m.logger.Info("WireGuard manager stopped successfully")
	return nil
}

// Shutdown 关闭管理器
func (m *manager) Shutdown(ctx context.Context) error {
	m.logger.Info("Shutting down WireGuard manager")

	// 先停止管理器
	if err := m.Stop(ctx); err != nil {
		m.logger.Error("Failed to stop manager during shutdown", zap.Error(err))
		// 继续关闭过程，不返回错误
	}

	// 等待所有后台goroutine完成
	select {
	case <-time.After(5 * time.Second):
		m.logger.Warn("Timeout waiting for background processes to stop")
	case <-ctx.Done():
		m.logger.Warn("Context cancelled during shutdown")
	}

	// 关闭WireGuard客户端
	if m.wgClient != nil {
		if err := m.wgClient.Close(); err != nil {
			m.logger.Error("Failed to close WireGuard client", zap.Error(err))
		}
		m.wgClient = nil
	}

	// 关闭命名空间感知的WireGuard客户端
	if m.namespaceWgClient != nil {
		if err := m.namespaceWgClient.Close(); err != nil {
			m.logger.Error("Failed to close namespace-aware WireGuard client", zap.Error(err))
		}
		m.namespaceWgClient = nil
	}

	// 关闭事件通道（如果还未关闭）
	if m.eventChan != nil {
		select {
		case <-m.eventChan:
			// 通道已关闭
		default:
			close(m.eventChan)
		}
		m.eventChan = nil
	}

	// 清理缓存和资源
	if m.keyManager != nil {
		// 如果有需要的话，可以添加KeyManager的清理方法
	}

	if m.configManager != nil {
		// 如果有需要的话，可以添加ConfigManager的清理方法
	}

	m.logger.Info("WireGuard manager shutdown completed")
	return nil
}

// GetNamespaceManager 获取命名空间管理器
func (m *manager) GetNamespaceManager() NamespaceManager {
	return m.namespaceManager
}

// CreateDevice 创建WireGuard设备
func (m *manager) CreateDevice(ctx context.Context, config *DeviceConfig) (*Device, error) {
	if config == nil {
		return nil, fmt.Errorf("device config cannot be nil")
	}

	// 验证配置
	if err := m.configManager.ValidateConfig(config); err != nil {
		return nil, fmt.Errorf("invalid device config: %w", err)
	}

	m.devicesMu.Lock()
	defer m.devicesMu.Unlock()

	// 检查设备是否已存在
	if _, exists := m.devices[config.Name]; exists {
		return nil, &Error{
			Code:    ErrDeviceExists,
			Message: "Device already exists",
			Details: config.Name,
		}
	}

	// 检查设备数量限制
	if m.options.MaxDevices > 0 && len(m.devices) >= m.options.MaxDevices {
		return nil, &Error{
			Code:    ErrSystemError,
			Message: "Maximum number of devices reached",
			Details: fmt.Sprintf("limit: %d", m.options.MaxDevices),
		}
	}

	m.logger.Info("Creating WireGuard device", zap.String("name", config.Name))

	// 创建设备
	device, err := m.createDeviceInternal(ctx, config)
	if err != nil {
		m.logger.Error("Failed to create device", zap.String("name", config.Name), zap.Error(err))
		return nil, err
	}

	// 存储设备
	m.devices[config.Name] = device

	// 发布事件
	m.publishEvent(EventDeviceCreated, config.Name, "Device created successfully", device)

	m.logger.Info("WireGuard device created successfully", zap.String("name", config.Name))
	return device, nil
}

// DeleteDevice 删除WireGuard设备
func (m *manager) DeleteDevice(ctx context.Context, name string) error {
	m.devicesMu.Lock()
	defer m.devicesMu.Unlock()

	device, exists := m.devices[name]
	if !exists {
		return &Error{
			Code:    ErrDeviceNotFound,
			Message: "Device not found",
			Details: name,
		}
	}

	m.logger.Info("Deleting WireGuard device", zap.String("name", name))

	// 停止设备
	if err := m.stopDevice(ctx, device); err != nil {
		m.logger.Error("Failed to stop device during deletion", zap.String("name", name), zap.Error(err))
		// 继续删除过程，即使停止失败
	}

	// 删除设备
	if err := m.deleteDeviceInternal(ctx, device); err != nil {
		m.logger.Error("Failed to delete device", zap.String("name", name), zap.Error(err))
		return err
	}

	// 从映射中删除
	delete(m.devices, name)

	// 发布事件
	m.publishEvent(EventDeviceDeleted, name, "Device deleted successfully", nil)

	m.logger.Info("WireGuard device deleted successfully", zap.String("name", name))
	return nil
}

// GetDevice 获取WireGuard设备
func (m *manager) GetDevice(ctx context.Context, name string) (*Device, error) {
	m.devicesMu.RLock()
	defer m.devicesMu.RUnlock()

	device, exists := m.devices[name]
	if !exists {
		return nil, &Error{
			Code:    ErrDeviceNotFound,
			Message: "Device not found",
			Details: name,
		}
	}

	// 更新设备状态
	if err := m.updateDeviceStatus(ctx, device); err != nil {
		m.logger.Error("Failed to update device status", zap.String("name", name), zap.Error(err))
	}

	return device, nil
}

// ListDevices 列出所有WireGuard设备
func (m *manager) ListDevices(ctx context.Context) ([]*Device, error) {
	m.devicesMu.RLock()
	defer m.devicesMu.RUnlock()

	devices := make([]*Device, 0, len(m.devices))
	for _, device := range m.devices {
		// 更新设备状态
		if err := m.updateDeviceStatus(ctx, device); err != nil {
			m.logger.Error("Failed to update device status", zap.String("name", device.Name), zap.Error(err))
		}
		devices = append(devices, device)
	}

	return devices, nil
}

// ConfigureDevice 配置WireGuard设备
func (m *manager) ConfigureDevice(ctx context.Context, name string, config *DeviceConfig) error {
	if config == nil {
		return fmt.Errorf("device config cannot be nil")
	}

	// 验证配置
	if err := m.configManager.ValidateConfig(config); err != nil {
		return fmt.Errorf("invalid device config: %w", err)
	}

	m.devicesMu.Lock()
	defer m.devicesMu.Unlock()

	device, exists := m.devices[name]
	if !exists {
		return &Error{
			Code:    ErrDeviceNotFound,
			Message: "Device not found",
			Details: name,
		}
	}

	m.logger.Info("Configuring WireGuard device", zap.String("name", name))

	// 应用配置
	if err := m.applyDeviceConfig(ctx, device, config); err != nil {
		m.logger.Error("Failed to configure device", zap.String("name", name), zap.Error(err))
		return err
	}

	// 更新设备配置
	device.Config = config
	device.UpdatedAt = time.Now()

	m.logger.Info("WireGuard device configured successfully", zap.String("name", name))
	return nil
}

// UpdateDevice 更新WireGuard设备
func (m *manager) UpdateDevice(ctx context.Context, name string, config *DeviceConfig) error {
	return m.ConfigureDevice(ctx, name, config)
}

// AddPeer 添加Peer到设备
func (m *manager) AddPeer(ctx context.Context, deviceName string, peer *PeerConfig) error {
	if peer == nil {
		return fmt.Errorf("peer config cannot be nil")
	}

	// 验证Peer配置
	if err := m.configManager.ValidatePeer(peer); err != nil {
		return fmt.Errorf("invalid peer config: %w", err)
	}

	m.devicesMu.Lock()
	defer m.devicesMu.Unlock()

	device, exists := m.devices[deviceName]
	if !exists {
		return &Error{
			Code:    ErrDeviceNotFound,
			Message: "Device not found",
			Details: deviceName,
		}
	}

	// 检查Peer数量限制
	if m.options.MaxPeersPerDevice > 0 && len(device.Config.Peers) >= m.options.MaxPeersPerDevice {
		return &Error{
			Code:    ErrSystemError,
			Message: "Maximum number of peers reached for device",
			Details: fmt.Sprintf("device: %s, limit: %d", deviceName, m.options.MaxPeersPerDevice),
		}
	}

	m.logger.Info("Adding peer to device", zap.String("device", deviceName), zap.String("peer", peer.PublicKey))

	// 添加Peer到配置
	if err := m.configManager.AddPeerToConfig(device.Config, peer); err != nil {
		return err
	}

	// 应用配置
	if err := m.applyDeviceConfig(ctx, device, device.Config); err != nil {
		// 回滚配置变更
		m.configManager.RemovePeerFromConfig(device.Config, peer.PublicKey)
		return err
	}

	// 更新设备
	device.UpdatedAt = time.Now()

	// 发布事件
	m.publishEvent(EventPeerAdded, deviceName, "Peer added successfully", peer)

	m.logger.Info("Peer added successfully", zap.String("device", deviceName), zap.String("peer", peer.PublicKey))
	return nil
}

// RemovePeer 从设备中移除Peer
func (m *manager) RemovePeer(ctx context.Context, deviceName string, publicKey string) error {
	m.devicesMu.Lock()
	defer m.devicesMu.Unlock()

	device, exists := m.devices[deviceName]
	if !exists {
		return &Error{
			Code:    ErrDeviceNotFound,
			Message: "Device not found",
			Details: deviceName,
		}
	}

	m.logger.Info("Removing peer from device", zap.String("device", deviceName), zap.String("peer", publicKey))

	// 从配置中移除Peer
	if err := m.configManager.RemovePeerFromConfig(device.Config, publicKey); err != nil {
		return err
	}

	// 应用配置
	if err := m.applyDeviceConfig(ctx, device, device.Config); err != nil {
		return err
	}

	// 更新设备
	device.UpdatedAt = time.Now()

	// 发布事件
	m.publishEvent(EventPeerRemoved, deviceName, "Peer removed successfully", map[string]string{"public_key": publicKey})

	m.logger.Info("Peer removed successfully", zap.String("device", deviceName), zap.String("peer", publicKey))
	return nil
}

// UpdatePeer 更新设备中的Peer
func (m *manager) UpdatePeer(ctx context.Context, deviceName string, peer *PeerConfig) error {
	if peer == nil {
		return fmt.Errorf("peer config cannot be nil")
	}

	// 验证Peer配置
	if err := m.configManager.ValidatePeer(peer); err != nil {
		return fmt.Errorf("invalid peer config: %w", err)
	}

	m.devicesMu.Lock()
	defer m.devicesMu.Unlock()

	device, exists := m.devices[deviceName]
	if !exists {
		return &Error{
			Code:    ErrDeviceNotFound,
			Message: "Device not found",
			Details: deviceName,
		}
	}

	m.logger.Info("Updating peer in device", zap.String("device", deviceName), zap.String("peer", peer.PublicKey))

	// 更新配置中的Peer
	if err := m.configManager.UpdatePeerInConfig(device.Config, peer); err != nil {
		return err
	}

	// 应用配置
	if err := m.applyDeviceConfig(ctx, device, device.Config); err != nil {
		return err
	}

	// 更新设备
	device.UpdatedAt = time.Now()

	m.logger.Info("Peer updated successfully", zap.String("device", deviceName), zap.String("peer", peer.PublicKey))
	return nil
}

// ListPeers 列出设备的所有Peer
func (m *manager) ListPeers(ctx context.Context, deviceName string) ([]*PeerConfig, error) {
	m.devicesMu.RLock()
	defer m.devicesMu.RUnlock()

	device, exists := m.devices[deviceName]
	if !exists {
		return nil, &Error{
			Code:    ErrDeviceNotFound,
			Message: "Device not found",
			Details: deviceName,
		}
	}

	// 更新Peer状态
	if err := m.updatePeerStatus(ctx, device); err != nil {
		m.logger.Error("Failed to update peer status", zap.String("device", deviceName), zap.Error(err))
	}

	return device.Config.Peers, nil
}

// GetDeviceStatus 获取设备状态
func (m *manager) GetDeviceStatus(ctx context.Context, name string) (*DeviceStatus, error) {
	m.devicesMu.RLock()
	defer m.devicesMu.RUnlock()

	device, exists := m.devices[name]
	if !exists {
		return nil, &Error{
			Code:    ErrDeviceNotFound,
			Message: "Device not found",
			Details: name,
		}
	}

	// 更新设备状态
	if err := m.updateDeviceStatus(ctx, device); err != nil {
		m.logger.Error("Failed to update device status", zap.String("name", name), zap.Error(err))
		return nil, err
	}

	return &device.Status, nil
}

// GetPeerStatus 获取Peer状态
func (m *manager) GetPeerStatus(ctx context.Context, deviceName, publicKey string) (*PeerStatus, error) {
	m.devicesMu.RLock()
	defer m.devicesMu.RUnlock()

	device, exists := m.devices[deviceName]
	if !exists {
		return nil, &Error{
			Code:    ErrDeviceNotFound,
			Message: "Device not found",
			Details: deviceName,
		}
	}

	// 更新Peer状态
	if err := m.updatePeerStatus(ctx, device); err != nil {
		m.logger.Error("Failed to update peer status", zap.String("device", deviceName), zap.Error(err))
		return nil, err
	}

	// 查找指定的Peer状态
	if peerStatus, exists := device.Status.Peers[publicKey]; exists {
		return peerStatus, nil
	}

	return nil, &Error{
		Code:    ErrPeerNotFound,
		Message: "Peer not found",
		Details: publicKey,
	}
}

// 内部方法

// createDeviceInternal 内部创建设备方法
func (m *manager) createDeviceInternal(ctx context.Context, config *DeviceConfig) (*Device, error) {
	// 解析私钥
	privateKey, err := m.keyManager.ParsePrivateKey(config.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}

	// 如果公钥为空，从私钥生成
	if config.PublicKey == "" {
		publicKey, err := m.keyManager.DerivePublicKey(privateKey)
		if err != nil {
			return nil, fmt.Errorf("failed to derive public key: %w", err)
		}
		config.PublicKey = publicKey.KeyString
	}

	// 1. 创建网络接口
	m.logger.Info("Creating network interface", zap.String("name", config.Name), zap.String("namespace", config.Namespace))

	if config.Namespace != "" {
		// 在指定命名空间中创建接口
		err = m.networkManager.CreateInterfaceInNamespace(config.Name, config.Namespace)
	} else {
		// 在默认命名空间中创建接口
		err = m.networkManager.CreateInterface(config.Name)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to create network interface: %w", err)
	}

	// 接口创建成功，后续如果出错会直接删除接口

	// 2. 设置 MTU
	if config.MTU > 0 {
		m.logger.Info("Setting interface MTU", zap.String("name", config.Name), zap.Int("mtu", config.MTU))

		if config.Namespace != "" {
			err = m.networkManager.SetMTUInNamespace(config.Name, config.MTU, config.Namespace)
		} else {
			err = m.networkManager.SetMTU(config.Name, config.MTU)
		}

		if err != nil {
			m.logger.Error("Failed to set MTU, keeping interface for debugging", zap.String("name", config.Name), zap.Error(err))
			return nil, fmt.Errorf("failed to set MTU: %w", err)
		}
	}

	// 3. 添加 IP 地址
	for _, address := range config.Address {
		m.logger.Info("Adding IP address to interface", zap.String("name", config.Name), zap.String("address", address))

		if config.Namespace != "" {
			err = m.networkManager.AddAddressInNamespace(config.Name, address, config.Namespace)
		} else {
			err = m.networkManager.AddAddress(config.Name, address)
		}

		if err != nil {
			m.logger.Error("Failed to add address, keeping interface for debugging", zap.String("name", config.Name), zap.String("address", address), zap.Error(err))
			return nil, fmt.Errorf("failed to add address %s: %w", address, err)
		}
	}

	// 创建设备对象
	device := &Device{
		Name:      config.Name,
		Namespace: config.Namespace,
		Config:    config,
		Status: DeviceStatus{
			Name:        config.Name,
			State:       DeviceStateInactive,
			Peers:       make(map[string]*PeerStatus),
			LastUpdated: time.Now(),
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 4. 启动接口
	m.logger.Info("Bringing interface up", zap.String("name", config.Name))

	if config.Namespace != "" {
		err = m.networkManager.SetInterfaceUpInNamespace(config.Name, config.Namespace)
	} else {
		err = m.networkManager.SetInterfaceUp(config.Name)
	}

	if err != nil {
		m.logger.Error("Failed to bring interface up, keeping interface for debugging", zap.String("name", config.Name), zap.Error(err))
		return nil, fmt.Errorf("failed to bring interface up: %w", err)
	}

	// 5. 应用 WireGuard 配置（密钥、端口、Peers等）
	if err := m.applyDeviceConfigWithNamespace(ctx, device, config); err != nil {
		m.logger.Error("Failed to apply WireGuard config, keeping interface for debugging", zap.String("name", config.Name), zap.Error(err))
		return nil, fmt.Errorf("failed to apply device config: %w", err)
	}

	// 设置设备状态为活跃
	device.Status.State = DeviceStateActive

	return device, nil
}

// deleteDeviceInternal 内部删除设备方法
func (m *manager) deleteDeviceInternal(ctx context.Context, device *Device) error {
	var err error

	if device.Config.Namespace != "" {
		// 在指定命名空间中删除接口
		err = m.namespaceManager.ExecuteInNamespace(device.Config.Namespace, func() error {
			// 1. 关闭接口
			m.logger.Info("Bringing interface down", zap.String("name", device.Name))
			if err := m.networkManager.SetInterfaceDown(device.Name); err != nil {
				m.logger.Warn("Failed to bring interface down", zap.String("name", device.Name), zap.Error(err))
				// 继续删除，不因为这个失败
			}

			// 2. 删除网络接口
			m.logger.Info("Removing WireGuard interface", zap.String("name", device.Name))
			return m.networkManager.DeleteInterface(device.Name)
		})
	} else {
		// 在默认命名空间中删除接口
		// 1. 关闭接口
		m.logger.Info("Bringing interface down", zap.String("name", device.Name))
		if err := m.networkManager.SetInterfaceDown(device.Name); err != nil {
			m.logger.Warn("Failed to bring interface down", zap.String("name", device.Name), zap.Error(err))
			// 继续删除，不因为这个失败
		}

		// 2. 删除网络接口
		m.logger.Info("Removing WireGuard interface", zap.String("name", device.Name))
		err = m.networkManager.DeleteInterface(device.Name)
	}

	if err != nil {
		return fmt.Errorf("failed to delete network interface: %w", err)
	}

	return nil
}

// stopDevice 停止设备
func (m *manager) stopDevice(ctx context.Context, device *Device) error {
	device.Status.State = DeviceStateStopping

	// 关闭设备相关的资源
	if device.device != nil {
		device.device.Close()
		device.device = nil
	}

	if device.tunDevice != nil {
		device.tunDevice.Close()
		device.tunDevice = nil
	}

	if device.uapi != nil {
		device.uapi.Close()
		device.uapi = nil
	}

	device.Status.State = DeviceStateInactive
	return nil
}

// applyDeviceConfigWithNamespace 使用命名空间感知的客户端应用设备配置
func (m *manager) applyDeviceConfigWithNamespace(ctx context.Context, device *Device, config *DeviceConfig) error {
	// 检查上下文是否已取消
	if ctx.Err() != nil {
		return ctx.Err()
	}

	// 解析私钥
	privateKey, err := wgtypes.ParseKey(config.PrivateKey)
	if err != nil {
		return fmt.Errorf("failed to parse private key: %w", err)
	}

	// 构建WireGuard配置
	wgConfig := wgtypes.Config{
		PrivateKey:   &privateKey,
		ReplacePeers: true, // 替换所有peers以确保配置一致性
	}

	// 设置监听端口
	if config.ListenPort > 0 {
		port := config.ListenPort
		wgConfig.ListenPort = &port
	}

	// 添加Peers
	for _, peer := range config.Peers {
		// 检查上下文是否已取消
		if ctx.Err() != nil {
			return ctx.Err()
		}

		peerKey, err := wgtypes.ParseKey(peer.PublicKey)
		if err != nil {
			return fmt.Errorf("failed to parse peer public key %s: %w", peer.PublicKey, err)
		}

		wgPeer := wgtypes.PeerConfig{
			PublicKey:         peerKey,
			ReplaceAllowedIPs: true, // 替换所有allowedIPs
		}

		// 设置预共享密钥
		if peer.PresharedKey != "" {
			presharedKey, err := wgtypes.ParseKey(peer.PresharedKey)
			if err != nil {
				return fmt.Errorf("failed to parse preshared key: %w", err)
			}
			wgPeer.PresharedKey = &presharedKey
		}

		// 设置允许的IP
		for _, allowedIP := range peer.AllowedIPs {
			var ipNet net.IPNet
			if _, parsedNet, err := net.ParseCIDR(allowedIP); err == nil {
				ipNet = *parsedNet
			} else if ip := net.ParseIP(allowedIP); ip != nil {
				// 单个IP地址，确定掩码长度
				if ip.To4() != nil {
					ipNet = net.IPNet{IP: ip, Mask: net.CIDRMask(32, 32)} // IPv4
				} else {
					ipNet = net.IPNet{IP: ip, Mask: net.CIDRMask(128, 128)} // IPv6
				}
			} else {
				return fmt.Errorf("failed to parse allowed IP %s: %w", allowedIP, err)
			}
			wgPeer.AllowedIPs = append(wgPeer.AllowedIPs, ipNet)
		}

		// 设置端点
		if peer.Endpoint != "" {
			endpoint, err := net.ResolveUDPAddr("udp", peer.Endpoint)
			if err != nil {
				return fmt.Errorf("failed to parse endpoint %s: %w", peer.Endpoint, err)
			}
			wgPeer.Endpoint = endpoint
		}

		// 设置持久性保持连接
		if peer.PersistentKeepalive > 0 {
			keepalive := time.Duration(peer.PersistentKeepalive) * time.Second
			wgPeer.PersistentKeepaliveInterval = &keepalive
		}

		wgConfig.Peers = append(wgConfig.Peers, wgPeer)
	}

	// 使用命名空间感知的客户端应用配置
	return m.namespaceWgClient.ConfigureDevice(config.Namespace, device.Name, wgConfig)
}

// applyDeviceConfig 应用设备配置
func (m *manager) applyDeviceConfig(ctx context.Context, device *Device, config *DeviceConfig) error {
	// 检查上下文是否已取消
	if ctx.Err() != nil {
		return ctx.Err()
	}

	// 解析私钥
	privateKey, err := wgtypes.ParseKey(config.PrivateKey)
	if err != nil {
		return fmt.Errorf("failed to parse private key: %w", err)
	}

	// 构建WireGuard配置
	wgConfig := wgtypes.Config{
		PrivateKey:   &privateKey,
		ReplacePeers: true, // 替换所有peers以确保配置一致性
	}

	// 设置监听端口
	if config.ListenPort > 0 {
		port := config.ListenPort
		wgConfig.ListenPort = &port
	}

	// 添加Peers
	for _, peer := range config.Peers {
		// 检查上下文是否已取消
		if ctx.Err() != nil {
			return ctx.Err()
		}

		peerKey, err := wgtypes.ParseKey(peer.PublicKey)
		if err != nil {
			return fmt.Errorf("failed to parse peer public key %s: %w", peer.PublicKey, err)
		}

		wgPeer := wgtypes.PeerConfig{
			PublicKey:         peerKey,
			ReplaceAllowedIPs: true, // 替换所有allowedIPs
		}

		// 设置预共享密钥
		if peer.PresharedKey != "" {
			presharedKey, err := wgtypes.ParseKey(peer.PresharedKey)
			if err != nil {
				return fmt.Errorf("failed to parse preshared key: %w", err)
			}
			wgPeer.PresharedKey = &presharedKey
		}

		// 设置允许的IP
		for _, allowedIP := range peer.AllowedIPs {
			var ipNet net.IPNet
			if _, parsedNet, err := net.ParseCIDR(allowedIP); err == nil {
				ipNet = *parsedNet
			} else if ip := net.ParseIP(allowedIP); ip != nil {
				// 单个IP地址，确定掩码长度
				if ip.To4() != nil {
					ipNet = net.IPNet{IP: ip, Mask: net.CIDRMask(32, 32)} // IPv4
				} else {
					ipNet = net.IPNet{IP: ip, Mask: net.CIDRMask(128, 128)} // IPv6
				}
			} else {
				return fmt.Errorf("failed to parse allowed IP %s: %w", allowedIP, err)
			}
			wgPeer.AllowedIPs = append(wgPeer.AllowedIPs, ipNet)
		}

		// 设置端点
		if peer.Endpoint != "" {
			endpoint, err := net.ResolveUDPAddr("udp", peer.Endpoint)
			if err != nil {
				return fmt.Errorf("failed to parse endpoint %s: %w", peer.Endpoint, err)
			}
			wgPeer.Endpoint = endpoint
		}

		// 设置持久性保持连接
		if peer.PersistentKeepalive > 0 {
			keepalive := time.Duration(peer.PersistentKeepalive) * time.Second
			wgPeer.PersistentKeepaliveInterval = &keepalive
		}

		wgConfig.Peers = append(wgConfig.Peers, wgPeer)
	}

	// 应用配置到WireGuard设备
	if err := m.wgClient.ConfigureDevice(device.Name, wgConfig); err != nil {
		return fmt.Errorf("failed to configure WireGuard device: %w", err)
	}

	return nil
}

// updateDeviceStatus 更新设备状态
func (m *manager) updateDeviceStatus(ctx context.Context, device *Device) error {
	// 使用命名空间感知的客户端获取设备状态
	wgDevice, err := m.namespaceWgClient.Device(device.Config.Namespace, device.Name)
	if err != nil {
		device.Status.State = DeviceStateError
		return fmt.Errorf("failed to get device status: %w", err)
	}

	// 更新基本状态信息
	device.Status.Name = wgDevice.Name
	device.Status.Type = wgDevice.Type.String()
	device.Status.PublicKey = wgDevice.PublicKey.String()
	device.Status.ListenPort = wgDevice.ListenPort
	device.Status.FirewallMark = wgDevice.FirewallMark
	device.Status.LastUpdated = time.Now()

	// 更新Peer状态
	peerStatusMap := make(map[string]*PeerStatus)
	for _, wgPeer := range wgDevice.Peers {
		peerStatus := &PeerStatus{
			PublicKey:           wgPeer.PublicKey.String(),
			Endpoint:            wgPeer.Endpoint.String(),
			LastHandshake:       &wgPeer.LastHandshakeTime,
			RxBytes:             wgPeer.ReceiveBytes,
			TxBytes:             wgPeer.TransmitBytes,
			PersistentKeepalive: int(wgPeer.PersistentKeepaliveInterval.Seconds()),
			ProtocolVersion:     wgPeer.ProtocolVersion,
		}

		// 设置允许的IP
		for _, allowedIP := range wgPeer.AllowedIPs {
			peerStatus.AllowedIPs = append(peerStatus.AllowedIPs, allowedIP.String())
		}

		// 设置预共享密钥（如果有）
		if wgPeer.PresharedKey != (wgtypes.Key{}) {
			peerStatus.PresharedKey = wgPeer.PresharedKey.String()
		}

		// 判断连接状态
		if time.Since(wgPeer.LastHandshakeTime) < 3*time.Minute {
			peerStatus.Connected = true
			peerStatus.LastSeen = &wgPeer.LastHandshakeTime
		}

		peerStatusMap[wgPeer.PublicKey.String()] = peerStatus
	}

	device.Status.Peers = peerStatusMap
	device.Status.PeerCount = len(peerStatusMap)

	// 计算总传输统计
	var totalRx, totalTx int64
	for _, peer := range peerStatusMap {
		totalRx += peer.RxBytes
		totalTx += peer.TxBytes
	}
	device.Status.RxBytes = totalRx
	device.Status.TxBytes = totalTx

	// 设置设备状态
	if len(wgDevice.Peers) > 0 {
		device.Status.State = DeviceStateActive
	} else {
		device.Status.State = DeviceStateInactive
	}

	return nil
}

// updatePeerStatus 更新Peer状态
func (m *manager) updatePeerStatus(ctx context.Context, device *Device) error {
	return m.updateDeviceStatus(ctx, device)
}

// discoverExistingDevices 发现现有的WireGuard设备
func (m *manager) discoverExistingDevices(ctx context.Context) error {
	// 发现默认命名空间中的设备
	devices, err := m.namespaceWgClient.Devices("")
	if err != nil {
		return fmt.Errorf("failed to list WireGuard devices: %w", err)
	}

	for _, wgDevice := range devices {
		m.logger.Info("Discovered existing WireGuard device", zap.String("name", wgDevice.Name))

		// 尝试从配置管理器加载配置
		config, err := m.configManager.LoadConfig(wgDevice.Name)
		if err != nil {
			m.logger.Warn("Failed to load config for existing device, creating default config",
				zap.String("name", wgDevice.Name), zap.Error(err))

			// 创建默认配置
			config = &DeviceConfig{
				Name:       wgDevice.Name,
				PrivateKey: wgDevice.PrivateKey.String(),
				PublicKey:  wgDevice.PublicKey.String(),
				ListenPort: wgDevice.ListenPort,
				MTU:        DefaultMTU,
			}

			// 添加现有的Peers
			for _, wgPeer := range wgDevice.Peers {
				peerConfig := &PeerConfig{
					PublicKey:           wgPeer.PublicKey.String(),
					Endpoint:            wgPeer.Endpoint.String(),
					PersistentKeepalive: int(wgPeer.PersistentKeepaliveInterval.Seconds()),
					CreatedAt:           time.Now(),
					UpdatedAt:           time.Now(),
				}

				// 添加允许的IP
				for _, allowedIP := range wgPeer.AllowedIPs {
					peerConfig.AllowedIPs = append(peerConfig.AllowedIPs, allowedIP.String())
				}

				// 设置预共享密钥（如果有）
				if wgPeer.PresharedKey != (wgtypes.Key{}) {
					peerConfig.PresharedKey = wgPeer.PresharedKey.String()
				}

				config.Peers = append(config.Peers, peerConfig)
			}
		}

		// 创建设备对象
		device := &Device{
			Name:   wgDevice.Name,
			Config: config,
			Status: DeviceStatus{
				Name:        wgDevice.Name,
				State:       DeviceStateActive,
				Peers:       make(map[string]*PeerStatus),
				LastUpdated: time.Now(),
			},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// 更新设备状态
		if err := m.updateDeviceStatus(ctx, device); err != nil {
			m.logger.Error("Failed to update discovered device status",
				zap.String("name", wgDevice.Name), zap.Error(err))
		}

		m.devices[wgDevice.Name] = device
	}

	m.logger.Info("Device discovery completed", zap.Int("count", len(devices)))
	return nil
}

// publishEvent 发布事件
func (m *manager) publishEvent(eventType EventType, device, message string, data interface{}) {
	if !m.options.EventsEnabled {
		return
	}

	event := &Event{
		Type:      eventType,
		Device:    device,
		Message:   message,
		Timestamp: time.Now(),
		Data:      data,
	}

	select {
	case m.eventChan <- event:
	default:
		m.logger.Warn("Event channel is full, dropping event", zap.String("type", string(eventType)))
	}
}

// eventProcessor 事件处理器
func (m *manager) eventProcessor(ctx context.Context) {
	for {
		select {
		case event := <-m.eventChan:
			m.logger.Debug("Processing event",
				zap.String("type", string(event.Type)),
				zap.String("device", event.Device),
				zap.String("message", event.Message))

			// 这里可以添加事件处理逻辑，如发送到外部系统、记录到数据库等

		case <-m.stopChan:
			m.logger.Info("Event processor stopped")
			return

		case <-ctx.Done():
			m.logger.Info("Event processor context cancelled")
			return
		}
	}
}

// metricsCollector 指标收集器
func (m *manager) metricsCollector(ctx context.Context) {
	ticker := time.NewTicker(m.options.MetricsInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			m.collectMetrics(ctx)

		case <-m.stopChan:
			m.logger.Info("Metrics collector stopped")
			return

		case <-ctx.Done():
			m.logger.Info("Metrics collector context cancelled")
			return
		}
	}
}

// collectMetrics 收集指标
func (m *manager) collectMetrics(ctx context.Context) {
	m.devicesMu.RLock()
	defer m.devicesMu.RUnlock()

	for _, device := range m.devices {
		if err := m.updateDeviceStatus(ctx, device); err != nil {
			m.logger.Error("Failed to update device status for metrics",
				zap.String("device", device.Name), zap.Error(err))
		}
	}

	m.logger.Debug("Metrics collection completed", zap.Int("devices", len(m.devices)))
}

// initLogger 初始化日志记录器
func initLogger(level, file string) (*zap.Logger, error) {
	config := zap.NewProductionConfig()

	// 设置日志级别
	switch level {
	case "debug":
		config.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
	case "info":
		config.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	case "warn":
		config.Level = zap.NewAtomicLevelAt(zap.WarnLevel)
	case "error":
		config.Level = zap.NewAtomicLevelAt(zap.ErrorLevel)
	default:
		config.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	}

	// 设置输出文件
	if file != "" {
		config.OutputPaths = []string{file}
		config.ErrorOutputPaths = []string{file}
	}

	return config.Build()
}
