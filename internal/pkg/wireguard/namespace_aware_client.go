//go:build linux

package wireguard

import (
	"fmt"
	"sync"

	"go.uber.org/zap"
	"golang.zx2c4.com/wireguard/wgctrl"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

// NamespaceAwareWireGuardClient 命名空间感知的 WireGuard 客户端
type NamespaceAwareWireGuardClient struct {
	// 命名空间管理器
	namespaceManager NamespaceManager

	// 每个命名空间的客户端缓存
	clients map[string]*wgctrl.Client
	mu      sync.RWMutex

	// 日志记录
	logger *zap.Logger
}

// NewNamespaceAwareWireGuardClient 创建命名空间感知的 WireGuard 客户端
func NewNamespaceAwareWireGuardClient(namespaceManager NamespaceManager, logger *zap.Logger) *NamespaceAwareWireGuardClient {
	if logger == nil {
		logger = zap.NewNop()
	}

	return &NamespaceAwareWireGuardClient{
		namespaceManager: namespaceManager,
		clients:          make(map[string]*wgctrl.Client),
		logger:           logger,
	}
}

// getClient 获取指定命名空间的 WireGuard 客户端
func (c *NamespaceAwareWireGuardClient) getClient(namespace string) (*wgctrl.Client, error) {
	c.mu.RLock()
	client, exists := c.clients[namespace]
	c.mu.RUnlock()

	if exists {
		return client, nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	// 双重检查
	if client, exists := c.clients[namespace]; exists {
		return client, nil
	}

	// 在指定命名空间中创建客户端
	var newClient *wgctrl.Client
	var err error

	if namespace == "" {
		// 默认命名空间
		newClient, err = wgctrl.New()
	} else {
		// 在指定命名空间中创建客户端
		err = c.namespaceManager.ExecuteInNamespace(namespace, func() error {
			newClient, err = wgctrl.New()
			return err
		})
	}

	if err != nil {
		return nil, fmt.Errorf("failed to create WireGuard client in namespace %s: %w", namespace, err)
	}

	c.clients[namespace] = newClient
	c.logger.Debug("Created WireGuard client for namespace", zap.String("namespace", namespace))

	return newClient, nil
}

// ConfigureDevice 在指定命名空间中配置 WireGuard 设备
func (c *NamespaceAwareWireGuardClient) ConfigureDevice(namespace, deviceName string, config wgtypes.Config) error {
	client, err := c.getClient(namespace)
	if err != nil {
		return err
	}

	if namespace == "" {
		// 默认命名空间
		return client.ConfigureDevice(deviceName, config)
	}

	// 在指定命名空间中执行配置
	return c.namespaceManager.ExecuteInNamespace(namespace, func() error {
		return client.ConfigureDevice(deviceName, config)
	})
}

// Device 在指定命名空间中获取 WireGuard 设备信息
func (c *NamespaceAwareWireGuardClient) Device(namespace, deviceName string) (*wgtypes.Device, error) {
	client, err := c.getClient(namespace)
	if err != nil {
		return nil, err
	}

	if namespace == "" {
		// 默认命名空间
		return client.Device(deviceName)
	}

	// 在指定命名空间中获取设备信息
	var device *wgtypes.Device
	err = c.namespaceManager.ExecuteInNamespace(namespace, func() error {
		device, err = client.Device(deviceName)
		return err
	})

	return device, err
}

// Devices 在指定命名空间中列出所有 WireGuard 设备
func (c *NamespaceAwareWireGuardClient) Devices(namespace string) ([]*wgtypes.Device, error) {
	client, err := c.getClient(namespace)
	if err != nil {
		return nil, err
	}

	if namespace == "" {
		// 默认命名空间
		return client.Devices()
	}

	// 在指定命名空间中列出设备
	var devices []*wgtypes.Device
	err = c.namespaceManager.ExecuteInNamespace(namespace, func() error {
		devices, err = client.Devices()
		return err
	})

	return devices, err
}

// Close 关闭所有客户端
func (c *NamespaceAwareWireGuardClient) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	var lastErr error
	for namespace, client := range c.clients {
		if err := client.Close(); err != nil {
			c.logger.Error("Failed to close WireGuard client",
				zap.String("namespace", namespace), zap.Error(err))
			lastErr = err
		}
	}

	c.clients = make(map[string]*wgctrl.Client)
	return lastErr
}

// removeClient 移除指定命名空间的客户端（当命名空间被删除时调用）
func (c *NamespaceAwareWireGuardClient) RemoveClient(namespace string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if client, exists := c.clients[namespace]; exists {
		err := client.Close()
		delete(c.clients, namespace)
		return err
	}

	return nil
}
