//go:build linux

package wireguard

import (
	"context"
	"fmt"
	nsutil "isoguard/internal/pkg/netns"
	"net"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
	"golang.zx2c4.com/wireguard/wgctrl"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

type manager struct {
	keyManager        KeyManager
	configManager     ConfigManager
	networkManager    NetworkManager
	namespaceManager  nsutil.Manager
	wgClient          *wgctrl.Client
	namespaceWgClient *NamespaceWireGuardClient
	devices           map[string]*Device
	devicesMu         sync.RWMutex
	options           *ManagerOptions
	eventChan         chan *Event
	stopChan          chan struct{}
	backgroundWg      sync.WaitGroup
	logger            *zap.Logger
	running           bool
	runningMu         sync.RWMutex
}

func NewManager(options *ManagerOptions) (Manager, error) {
	if options == nil {
		options = &ManagerOptions{
			DefaultMTU:      DefaultMTU,
			MetricsInterval: DefaultMetricsInterval,
			EventBufferSize: DefaultEventBufferSize,
		}
	}
	if options.MetricsInterval <= 0 {
		options.MetricsInterval = DefaultMetricsInterval
	}
	if options.EventBufferSize <= 0 {
		options.EventBufferSize = DefaultEventBufferSize
	}
	logger, err := initLogger(options.LogLevel, options.LogFile)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize logger: %w", err)
	}
	wgClient, err := wgctrl.New()
	if err != nil {
		return nil, fmt.Errorf("failed to create WireGuard client: %w", err)
	}
	keyManager, err := NewKeyManager(options.KeyDir)
	if err != nil {
		return nil, fmt.Errorf("failed to create key manager: %w", err)
	}
	configManager, err := NewConfigManager(options.ConfigDir)
	if err != nil {
		return nil, fmt.Errorf("failed to create config manager: %w", err)
	}
	networkManager := NewNetworkManager()
	namespaceManager := nsutil.NewManager(logger)
	networkManager.SetNamespaceManager(namespaceManager)
	namespaceWgClient := NewNamespaceWireGuardClient(namespaceManager, logger)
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
func (m *manager) Start(ctx context.Context) error {
	m.runningMu.Lock()
	defer m.runningMu.Unlock()
	if m.running {
		return fmt.Errorf("manager is already running")
	}
	m.stopChan = make(chan struct{})
	m.logger.Info("Starting WireGuard manager")
	if err := m.discoverExistingDevices(ctx); err != nil {
		m.logger.Error("Failed to discover existing devices", zap.Error(err))
		return fmt.Errorf("failed to discover existing devices: %w", err)
	}
	if m.options.MetricsEnabled {
		m.backgroundWg.Add(1)
		go m.metricsCollector(ctx)
	}
	if m.options.EventsEnabled {
		m.backgroundWg.Add(1)
		go m.eventProcessor(ctx)
	}
	m.running = true
	m.publishEvent(EventDeviceCreated, "", "Manager started successfully", nil)
	m.logger.Info("WireGuard manager started successfully")
	return nil
}
func (m *manager) Stop(ctx context.Context) error {
	m.runningMu.Lock()
	defer m.runningMu.Unlock()
	if !m.running {
		return fmt.Errorf("manager is not running")
	}
	m.logger.Info("Stopping WireGuard manager")
	m.devicesMu.Lock()
	for name, device := range m.devices {
		if err := m.stopDevice(ctx, device); err != nil {
			m.logger.Error("Failed to stop device", zap.String("device", name), zap.Error(err))
		}
	}
	m.devicesMu.Unlock()
	close(m.stopChan)
	m.running = false
	m.publishEvent(EventDeviceStopped, "", "Manager stopped successfully", nil)
	m.logger.Info("WireGuard manager stopped successfully")
	return nil
}
func (m *manager) Shutdown(ctx context.Context) error {
	m.logger.Info("Shutting down WireGuard manager")
	if err := m.Stop(ctx); err != nil {
		if strings.Contains(err.Error(), "not running") {
			m.logger.Debug("WireGuard manager was already stopped")
		} else {
			m.logger.Error("Failed to stop manager during shutdown", zap.Error(err))
		}
	}
	backgroundDone := make(chan struct{})
	go func() {
		m.backgroundWg.Wait()
		close(backgroundDone)
	}()
	select {
	case <-backgroundDone:
		m.logger.Debug("Background processes stopped")
	case <-time.After(5 * time.Second):
		m.logger.Warn("Timeout waiting for background processes to stop")
	case <-ctx.Done():
		m.logger.Warn("Context cancelled during shutdown")
	}
	if m.wgClient != nil {
		if err := m.wgClient.Close(); err != nil {
			m.logger.Error("Failed to close WireGuard client", zap.Error(err))
		}
		m.wgClient = nil
	}
	if m.namespaceWgClient != nil {
		if err := m.namespaceWgClient.Close(); err != nil {
			m.logger.Error("Failed to close namespace-aware WireGuard client", zap.Error(err))
		}
		m.namespaceWgClient = nil
	}
	if m.eventChan != nil {
		select {
		case <-m.eventChan:
		default:
			close(m.eventChan)
		}
		m.eventChan = nil
	}
	if m.keyManager != nil {
	}
	if m.configManager != nil {
	}
	m.logger.Info("WireGuard manager shutdown completed")
	return nil
}
func (m *manager) GetNamespaceManager() nsutil.Manager {
	return m.namespaceManager
}
func (m *manager) CreateDevice(ctx context.Context, config *DeviceConfig) (*Device, error) {
	if config == nil {
		return nil, fmt.Errorf("device config cannot be nil")
	}
	if err := m.configManager.ValidateConfig(config); err != nil {
		return nil, fmt.Errorf("invalid device config: %w", err)
	}
	m.devicesMu.Lock()
	defer m.devicesMu.Unlock()
	if _, exists := m.devices[config.Name]; exists {
		return nil, &Error{
			Code:    ErrDeviceExists,
			Message: "Device already exists",
			Details: config.Name,
		}
	}
	if m.options.MaxDevices > 0 && len(m.devices) >= m.options.MaxDevices {
		return nil, &Error{
			Code:    ErrSystemError,
			Message: "Maximum number of devices reached",
			Details: fmt.Sprintf("limit: %d", m.options.MaxDevices),
		}
	}
	m.logger.Info("Creating WireGuard device", zap.String("name", config.Name))
	device, err := m.createDeviceInternal(ctx, config)
	if err != nil {
		m.logger.Error("Failed to create device", zap.String("name", config.Name), zap.Error(err))
		return nil, err
	}
	m.devices[config.Name] = device
	m.publishEvent(EventDeviceCreated, config.Name, "Device created successfully", device)
	m.logger.Info("WireGuard device created successfully", zap.String("name", config.Name))
	return device, nil
}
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
	if err := m.stopDevice(ctx, device); err != nil {
		m.logger.Error("Failed to stop device during deletion", zap.String("name", name), zap.Error(err))
	}
	if err := m.deleteDeviceInternal(ctx, device); err != nil {
		m.logger.Error("Failed to delete device", zap.String("name", name), zap.Error(err))
		return err
	}
	delete(m.devices, name)
	m.publishEvent(EventDeviceDeleted, name, "Device deleted successfully", nil)
	m.logger.Info("WireGuard device deleted successfully", zap.String("name", name))
	return nil
}
func (m *manager) GetDevice(ctx context.Context, name string) (*Device, error) {
	m.devicesMu.Lock()
	defer m.devicesMu.Unlock()
	device, exists := m.devices[name]
	if !exists {
		return nil, &Error{
			Code:    ErrDeviceNotFound,
			Message: "Device not found",
			Details: name,
		}
	}
	if err := m.updateDeviceStatus(ctx, device); err != nil {
		m.logger.Error("Failed to update device status", zap.String("name", name), zap.Error(err))
	}
	return device, nil
}
func (m *manager) ListDevices(ctx context.Context) ([]*Device, error) {
	m.devicesMu.Lock()
	defer m.devicesMu.Unlock()
	devices := make([]*Device, 0, len(m.devices))
	for _, device := range m.devices {
		if err := m.updateDeviceStatus(ctx, device); err != nil {
			m.logger.Error("Failed to update device status", zap.String("name", device.Name), zap.Error(err))
		}
		devices = append(devices, device)
	}
	return devices, nil
}
func (m *manager) ConfigureDevice(ctx context.Context, name string, config *DeviceConfig) error {
	if config == nil {
		return fmt.Errorf("device config cannot be nil")
	}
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
	if err := m.applyDeviceConfig(ctx, device, config); err != nil {
		m.logger.Error("Failed to configure device", zap.String("name", name), zap.Error(err))
		return err
	}
	device.Config = config
	device.UpdatedAt = time.Now()
	m.logger.Info("WireGuard device configured successfully", zap.String("name", name))
	return nil
}
func (m *manager) UpdateDevice(ctx context.Context, name string, config *DeviceConfig) error {
	return m.ConfigureDevice(ctx, name, config)
}
func (m *manager) AddPeer(ctx context.Context, deviceName string, peer *PeerConfig) error {
	if peer == nil {
		return fmt.Errorf("peer config cannot be nil")
	}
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
	if m.options.MaxPeersPerDevice > 0 && len(device.Config.Peers) >= m.options.MaxPeersPerDevice {
		return &Error{
			Code:    ErrSystemError,
			Message: "Maximum number of peers reached for device",
			Details: fmt.Sprintf("device: %s, limit: %d", deviceName, m.options.MaxPeersPerDevice),
		}
	}
	m.logger.Info("Adding peer to device", zap.String("device", deviceName), zap.String("peer", peer.PublicKey))
	if err := m.configManager.AddPeerToConfig(device.Config, peer); err != nil {
		return err
	}
	if err := m.applyDeviceConfig(ctx, device, device.Config); err != nil {
		m.configManager.RemovePeerFromConfig(device.Config, peer.PublicKey)
		return err
	}
	device.UpdatedAt = time.Now()
	m.publishEvent(EventPeerAdded, deviceName, "Peer added successfully", peer)
	m.logger.Info("Peer added successfully", zap.String("device", deviceName), zap.String("peer", peer.PublicKey))
	return nil
}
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
	if err := m.configManager.RemovePeerFromConfig(device.Config, publicKey); err != nil {
		return err
	}
	if err := m.applyDeviceConfig(ctx, device, device.Config); err != nil {
		return err
	}
	device.UpdatedAt = time.Now()
	m.publishEvent(EventPeerRemoved, deviceName, "Peer removed successfully", map[string]string{"public_key": publicKey})
	m.logger.Info("Peer removed successfully", zap.String("device", deviceName), zap.String("peer", publicKey))
	return nil
}
func (m *manager) UpdatePeer(ctx context.Context, deviceName string, peer *PeerConfig) error {
	if peer == nil {
		return fmt.Errorf("peer config cannot be nil")
	}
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
	if err := m.configManager.UpdatePeerInConfig(device.Config, peer); err != nil {
		return err
	}
	if err := m.applyDeviceConfig(ctx, device, device.Config); err != nil {
		return err
	}
	device.UpdatedAt = time.Now()
	m.logger.Info("Peer updated successfully", zap.String("device", deviceName), zap.String("peer", peer.PublicKey))
	return nil
}
func (m *manager) ListPeers(ctx context.Context, deviceName string) ([]*PeerConfig, error) {
	m.devicesMu.Lock()
	defer m.devicesMu.Unlock()
	device, exists := m.devices[deviceName]
	if !exists {
		return nil, &Error{
			Code:    ErrDeviceNotFound,
			Message: "Device not found",
			Details: deviceName,
		}
	}
	if err := m.updatePeerStatus(ctx, device); err != nil {
		m.logger.Error("Failed to update peer status", zap.String("device", deviceName), zap.Error(err))
	}
	return device.Config.Peers, nil
}
func (m *manager) GetDeviceStatus(ctx context.Context, name string) (*DeviceStatus, error) {
	m.devicesMu.Lock()
	defer m.devicesMu.Unlock()
	device, exists := m.devices[name]
	if !exists {
		return nil, &Error{
			Code:    ErrDeviceNotFound,
			Message: "Device not found",
			Details: name,
		}
	}
	if err := m.updateDeviceStatus(ctx, device); err != nil {
		m.logger.Error("Failed to update device status", zap.String("name", name), zap.Error(err))
		return nil, err
	}
	return &device.Status, nil
}
func (m *manager) GetPeerStatus(ctx context.Context, deviceName, publicKey string) (*PeerStatus, error) {
	m.devicesMu.Lock()
	defer m.devicesMu.Unlock()
	device, exists := m.devices[deviceName]
	if !exists {
		return nil, &Error{
			Code:    ErrDeviceNotFound,
			Message: "Device not found",
			Details: deviceName,
		}
	}
	if err := m.updatePeerStatus(ctx, device); err != nil {
		m.logger.Error("Failed to update peer status", zap.String("device", deviceName), zap.Error(err))
		return nil, err
	}
	if peerStatus, exists := device.Status.Peers[publicKey]; exists {
		return peerStatus, nil
	}
	return nil, &Error{
		Code:    ErrPeerNotFound,
		Message: "Peer not found",
		Details: publicKey,
	}
}
func (m *manager) createDeviceInternal(ctx context.Context, config *DeviceConfig) (*Device, error) {
	privateKey, err := m.keyManager.ParsePrivateKey(config.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}
	if config.PublicKey == "" {
		publicKey, err := m.keyManager.DerivePublicKey(privateKey)
		if err != nil {
			return nil, fmt.Errorf("failed to derive public key: %w", err)
		}
		config.PublicKey = publicKey.KeyString
	}
	m.logger.Info("Creating network interface", zap.String("name", config.Name), zap.String("namespace", config.Namespace))
	interfaceExists := false
	if config.Namespace != "" {
		err = m.namespaceManager.ExecuteInNamespace(config.Namespace, func() error {
			var existsErr error
			interfaceExists, existsErr = m.networkManager.InterfaceExists(config.Name)
			return existsErr
		})
	} else {
		interfaceExists, err = m.networkManager.InterfaceExists(config.Name)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to check existing interface %s: %w", config.Name, err)
	}

	if interfaceExists {
		m.logger.Info("WireGuard interface already exists; reusing existing interface",
			zap.String("name", config.Name),
			zap.String("namespace", config.Namespace))
	} else if config.Namespace != "" {
		err = m.networkManager.CreateInterfaceInNamespace(config.Name, config.Namespace)
	} else {
		err = m.networkManager.CreateInterface(config.Name)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to create network interface: %w", err)
	}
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
	for _, address := range config.Address {
		m.logger.Info("Adding IP address to interface", zap.String("name", config.Name), zap.String("address", address))
		if config.Namespace != "" {
			err = m.networkManager.AddAddressInNamespace(config.Name, address, config.Namespace)
		} else {
			err = m.networkManager.AddAddress(config.Name, address)
		}
		if err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "file exists") {
				m.logger.Debug("Interface address already configured; skipping",
					zap.String("name", config.Name),
					zap.String("address", address))
				continue
			}
			m.logger.Error("Failed to add address, keeping interface for debugging", zap.String("name", config.Name), zap.String("address", address), zap.Error(err))
			return nil, fmt.Errorf("failed to add address %s: %w", address, err)
		}
	}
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
	if err := m.applyDeviceConfigWithNamespace(ctx, device, config); err != nil {
		m.logger.Error("Failed to apply WireGuard config, keeping interface for debugging", zap.String("name", config.Name), zap.Error(err))
		return nil, fmt.Errorf("failed to apply device config: %w", err)
	}
	device.Status.State = DeviceStateActive
	return device, nil
}
func (m *manager) deleteDeviceInternal(ctx context.Context, device *Device) error {
	var err error
	if device.Config.Namespace != "" {
		err = m.namespaceManager.ExecuteInNamespace(device.Config.Namespace, func() error {
			m.logger.Info("Bringing interface down", zap.String("name", device.Name))
			if err := m.networkManager.SetInterfaceDown(device.Name); err != nil {
				m.logger.Warn("Failed to bring interface down", zap.String("name", device.Name), zap.Error(err))
			}
			m.logger.Info("Removing WireGuard interface", zap.String("name", device.Name))
			return m.networkManager.DeleteInterface(device.Name)
		})
	} else {
		m.logger.Info("Bringing interface down", zap.String("name", device.Name))
		if err := m.networkManager.SetInterfaceDown(device.Name); err != nil {
			m.logger.Warn("Failed to bring interface down", zap.String("name", device.Name), zap.Error(err))
		}
		m.logger.Info("Removing WireGuard interface", zap.String("name", device.Name))
		err = m.networkManager.DeleteInterface(device.Name)
	}
	if err != nil {
		return fmt.Errorf("failed to delete network interface: %w", err)
	}
	return nil
}
func (m *manager) stopDevice(ctx context.Context, device *Device) error {
	device.Status.State = DeviceStateStopping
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
func (m *manager) applyDeviceConfigWithNamespace(ctx context.Context, device *Device, config *DeviceConfig) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	privateKey, err := wgtypes.ParseKey(config.PrivateKey)
	if err != nil {
		return fmt.Errorf("failed to parse private key: %w", err)
	}
	wgConfig := wgtypes.Config{
		PrivateKey:   &privateKey,
		ReplacePeers: true,
	}
	if config.ListenPort > 0 {
		port := config.ListenPort
		wgConfig.ListenPort = &port
	}
	for _, peer := range config.Peers {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		peerKey, err := wgtypes.ParseKey(peer.PublicKey)
		if err != nil {
			return fmt.Errorf("failed to parse peer public key %s: %w", peer.PublicKey, err)
		}
		wgPeer := wgtypes.PeerConfig{
			PublicKey:         peerKey,
			ReplaceAllowedIPs: true,
		}
		if peer.PresharedKey != "" {
			presharedKey, err := wgtypes.ParseKey(peer.PresharedKey)
			if err != nil {
				return fmt.Errorf("failed to parse preshared key: %w", err)
			}
			wgPeer.PresharedKey = &presharedKey
		}
		for _, allowedIP := range peer.AllowedIPs {
			var ipNet net.IPNet
			if _, parsedNet, err := net.ParseCIDR(allowedIP); err == nil {
				ipNet = *parsedNet
			} else if ip := net.ParseIP(allowedIP); ip != nil {
				if ip.To4() != nil {
					ipNet = net.IPNet{IP: ip, Mask: net.CIDRMask(32, 32)}
				} else {
					ipNet = net.IPNet{IP: ip, Mask: net.CIDRMask(128, 128)}
				}
			} else {
				return fmt.Errorf("failed to parse allowed IP %s: %w", allowedIP, err)
			}
			wgPeer.AllowedIPs = append(wgPeer.AllowedIPs, ipNet)
		}
		if peer.Endpoint != "" {
			endpoint, err := net.ResolveUDPAddr("udp", peer.Endpoint)
			if err != nil {
				return fmt.Errorf("failed to parse endpoint %s: %w", peer.Endpoint, err)
			}
			wgPeer.Endpoint = endpoint
		}
		if peer.PersistentKeepalive > 0 {
			keepalive := time.Duration(peer.PersistentKeepalive) * time.Second
			wgPeer.PersistentKeepaliveInterval = &keepalive
		}
		wgConfig.Peers = append(wgConfig.Peers, wgPeer)
	}
	return m.namespaceWgClient.ConfigureDevice(config.Namespace, device.Name, wgConfig)
}
func (m *manager) applyDeviceConfig(ctx context.Context, device *Device, config *DeviceConfig) error {
	if config != nil && config.Namespace != "" {
		return m.applyDeviceConfigWithNamespace(ctx, device, config)
	}

	if ctx.Err() != nil {
		return ctx.Err()
	}
	privateKey, err := wgtypes.ParseKey(config.PrivateKey)
	if err != nil {
		return fmt.Errorf("failed to parse private key: %w", err)
	}
	wgConfig := wgtypes.Config{
		PrivateKey:   &privateKey,
		ReplacePeers: true,
	}
	if config.ListenPort > 0 {
		port := config.ListenPort
		wgConfig.ListenPort = &port
	}
	for _, peer := range config.Peers {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		peerKey, err := wgtypes.ParseKey(peer.PublicKey)
		if err != nil {
			return fmt.Errorf("failed to parse peer public key %s: %w", peer.PublicKey, err)
		}
		wgPeer := wgtypes.PeerConfig{
			PublicKey:         peerKey,
			ReplaceAllowedIPs: true,
		}
		if peer.PresharedKey != "" {
			presharedKey, err := wgtypes.ParseKey(peer.PresharedKey)
			if err != nil {
				return fmt.Errorf("failed to parse preshared key: %w", err)
			}
			wgPeer.PresharedKey = &presharedKey
		}
		for _, allowedIP := range peer.AllowedIPs {
			var ipNet net.IPNet
			if _, parsedNet, err := net.ParseCIDR(allowedIP); err == nil {
				ipNet = *parsedNet
			} else if ip := net.ParseIP(allowedIP); ip != nil {
				if ip.To4() != nil {
					ipNet = net.IPNet{IP: ip, Mask: net.CIDRMask(32, 32)}
				} else {
					ipNet = net.IPNet{IP: ip, Mask: net.CIDRMask(128, 128)}
				}
			} else {
				return fmt.Errorf("failed to parse allowed IP %s: %w", allowedIP, err)
			}
			wgPeer.AllowedIPs = append(wgPeer.AllowedIPs, ipNet)
		}
		if peer.Endpoint != "" {
			endpoint, err := net.ResolveUDPAddr("udp", peer.Endpoint)
			if err != nil {
				return fmt.Errorf("failed to parse endpoint %s: %w", peer.Endpoint, err)
			}
			wgPeer.Endpoint = endpoint
		}
		if peer.PersistentKeepalive > 0 {
			keepalive := time.Duration(peer.PersistentKeepalive) * time.Second
			wgPeer.PersistentKeepaliveInterval = &keepalive
		}
		wgConfig.Peers = append(wgConfig.Peers, wgPeer)
	}
	if err := m.wgClient.ConfigureDevice(device.Name, wgConfig); err != nil {
		return fmt.Errorf("failed to configure WireGuard device: %w", err)
	}
	return nil
}
func (m *manager) updateDeviceStatus(ctx context.Context, device *Device) error {
	wgDevice, err := m.namespaceWgClient.Device(device.Config.Namespace, device.Name)
	if err != nil {
		device.Status.State = DeviceStateError
		return fmt.Errorf("failed to get device status: %w", err)
	}
	device.Status.Name = wgDevice.Name
	device.Status.Type = wgDevice.Type.String()
	device.Status.PublicKey = wgDevice.PublicKey.String()
	device.Status.ListenPort = wgDevice.ListenPort
	device.Status.FirewallMark = wgDevice.FirewallMark
	device.Status.LastUpdated = time.Now()
	peerStatusMap := make(map[string]*PeerStatus)
	for _, wgPeer := range wgDevice.Peers {
		peerStatus := &PeerStatus{
			PublicKey:           wgPeer.PublicKey.String(),
			Endpoint:            udpAddrString(wgPeer.Endpoint),
			LastHandshake:       &wgPeer.LastHandshakeTime,
			RxBytes:             wgPeer.ReceiveBytes,
			TxBytes:             wgPeer.TransmitBytes,
			PersistentKeepalive: int(wgPeer.PersistentKeepaliveInterval.Seconds()),
			ProtocolVersion:     wgPeer.ProtocolVersion,
		}
		for _, allowedIP := range wgPeer.AllowedIPs {
			peerStatus.AllowedIPs = append(peerStatus.AllowedIPs, allowedIP.String())
		}
		if wgPeer.PresharedKey != (wgtypes.Key{}) {
			peerStatus.PresharedKey = wgPeer.PresharedKey.String()
		}
		if time.Since(wgPeer.LastHandshakeTime) < 3*time.Minute {
			peerStatus.Connected = true
			peerStatus.LastSeen = &wgPeer.LastHandshakeTime
		}
		peerStatusMap[wgPeer.PublicKey.String()] = peerStatus
	}
	device.Status.Peers = peerStatusMap
	device.Status.PeerCount = len(peerStatusMap)
	var totalRx, totalTx int64
	for _, peer := range peerStatusMap {
		totalRx += peer.RxBytes
		totalTx += peer.TxBytes
	}
	device.Status.RxBytes = totalRx
	device.Status.TxBytes = totalTx
	if len(wgDevice.Peers) > 0 {
		device.Status.State = DeviceStateActive
	} else {
		device.Status.State = DeviceStateInactive
	}
	return nil
}
func (m *manager) updatePeerStatus(ctx context.Context, device *Device) error {
	return m.updateDeviceStatus(ctx, device)
}
func (m *manager) discoverExistingDevices(ctx context.Context) error {
	devices, err := m.namespaceWgClient.Devices("")
	if err != nil {
		return fmt.Errorf("failed to list WireGuard devices: %w", err)
	}
	for _, wgDevice := range devices {
		m.logger.Info("Discovered existing WireGuard device", zap.String("name", wgDevice.Name))
		config, err := m.configManager.LoadConfig(wgDevice.Name)
		if err != nil {
			m.logger.Warn("Failed to load config for existing device, creating default config",
				zap.String("name", wgDevice.Name), zap.Error(err))
			config = &DeviceConfig{
				Name:       wgDevice.Name,
				PrivateKey: wgDevice.PrivateKey.String(),
				PublicKey:  wgDevice.PublicKey.String(),
				ListenPort: wgDevice.ListenPort,
				MTU:        DefaultMTU,
			}
			for _, wgPeer := range wgDevice.Peers {
				peerConfig := &PeerConfig{
					PublicKey:           wgPeer.PublicKey.String(),
					Endpoint:            udpAddrString(wgPeer.Endpoint),
					PersistentKeepalive: int(wgPeer.PersistentKeepaliveInterval.Seconds()),
					CreatedAt:           time.Now(),
					UpdatedAt:           time.Now(),
				}
				for _, allowedIP := range wgPeer.AllowedIPs {
					peerConfig.AllowedIPs = append(peerConfig.AllowedIPs, allowedIP.String())
				}
				if wgPeer.PresharedKey != (wgtypes.Key{}) {
					peerConfig.PresharedKey = wgPeer.PresharedKey.String()
				}
				config.Peers = append(config.Peers, peerConfig)
			}
		}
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
		if err := m.updateDeviceStatus(ctx, device); err != nil {
			m.logger.Error("Failed to update discovered device status",
				zap.String("name", wgDevice.Name), zap.Error(err))
		}
		m.devices[wgDevice.Name] = device
	}
	m.logger.Info("Device discovery completed", zap.Int("count", len(devices)))
	return nil
}

func udpAddrString(addr *net.UDPAddr) string {
	if addr == nil {
		return ""
	}
	return addr.String()
}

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
func (m *manager) eventProcessor(ctx context.Context) {
	defer m.backgroundWg.Done()
	for {
		select {
		case event := <-m.eventChan:
			m.logger.Debug("Processing event",
				zap.String("type", string(event.Type)),
				zap.String("device", event.Device),
				zap.String("message", event.Message))
		case <-m.stopChan:
			m.logger.Info("Event processor stopped")
			return
		case <-ctx.Done():
			m.logger.Info("Event processor context cancelled")
			return
		}
	}
}
func (m *manager) metricsCollector(ctx context.Context) {
	defer m.backgroundWg.Done()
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
func (m *manager) collectMetrics(ctx context.Context) {
	m.devicesMu.Lock()
	defer m.devicesMu.Unlock()
	for _, device := range m.devices {
		if err := m.updateDeviceStatus(ctx, device); err != nil {
			m.logger.Error("Failed to update device status for metrics",
				zap.String("device", device.Name), zap.Error(err))
		}
	}
	m.logger.Debug("Metrics collection completed", zap.Int("devices", len(m.devices)))
}
func initLogger(level, file string) (*zap.Logger, error) {
	config := zap.NewProductionConfig()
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
	if file != "" {
		config.OutputPaths = []string{file}
		config.ErrorOutputPaths = []string{file}
	}
	return config.Build()
}
