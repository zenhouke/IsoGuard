//go:build linux

package wireguard

import (
	"fmt"
	nsutil "isoguard/internal/pkg/netns"
	"strings"
	"sync"

	"go.uber.org/zap"
	"golang.zx2c4.com/wireguard/wgctrl"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

type NamespaceWireGuardClient struct {
	namespaceManager nsutil.Manager
	clients          map[string]*wgctrl.Client
	mu               sync.RWMutex
	logger           *zap.Logger
}

func NewNamespaceWireGuardClient(namespaceManager nsutil.Manager, logger *zap.Logger) *NamespaceWireGuardClient {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &NamespaceWireGuardClient{
		namespaceManager: namespaceManager,
		clients:          make(map[string]*wgctrl.Client),
		logger:           logger,
	}
}

func (c *NamespaceWireGuardClient) getClient(namespace string) (*wgctrl.Client, error) {
	c.mu.RLock()
	client, exists := c.clients[namespace]
	c.mu.RUnlock()
	if exists {
		return client, nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if client, exists := c.clients[namespace]; exists {
		return client, nil
	}

	var newClient *wgctrl.Client
	var err error
	if namespace == "" {
		newClient, err = wgctrl.New()
	} else {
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

func (c *NamespaceWireGuardClient) ConfigureDevice(namespace, deviceName string, config wgtypes.Config) error {
	err := c.configureDeviceWithClient(namespace, deviceName, config)
	if namespace != "" && shouldRefreshClient(err) {
		_ = c.RemoveClient(namespace)
		return c.configureDeviceWithClient(namespace, deviceName, config)
	}
	return err
}

func (c *NamespaceWireGuardClient) Device(namespace, deviceName string) (*wgtypes.Device, error) {
	device, err := c.deviceWithClient(namespace, deviceName)
	if namespace != "" && shouldRefreshClient(err) {
		_ = c.RemoveClient(namespace)
		return c.deviceWithClient(namespace, deviceName)
	}
	return device, err
}

func (c *NamespaceWireGuardClient) Devices(namespace string) ([]*wgtypes.Device, error) {
	devices, err := c.devicesWithClient(namespace)
	if namespace != "" && shouldRefreshClient(err) {
		_ = c.RemoveClient(namespace)
		return c.devicesWithClient(namespace)
	}
	return devices, err
}

func (c *NamespaceWireGuardClient) configureDeviceWithClient(namespace, deviceName string, config wgtypes.Config) error {
	client, err := c.getClient(namespace)
	if err != nil {
		return err
	}
	if namespace == "" {
		return client.ConfigureDevice(deviceName, config)
	}
	return c.namespaceManager.ExecuteInNamespace(namespace, func() error {
		return client.ConfigureDevice(deviceName, config)
	})
}

func (c *NamespaceWireGuardClient) deviceWithClient(namespace, deviceName string) (*wgtypes.Device, error) {
	client, err := c.getClient(namespace)
	if err != nil {
		return nil, err
	}
	if namespace == "" {
		return client.Device(deviceName)
	}
	var device *wgtypes.Device
	err = c.namespaceManager.ExecuteInNamespace(namespace, func() error {
		device, err = client.Device(deviceName)
		return err
	})
	return device, err
}

func (c *NamespaceWireGuardClient) devicesWithClient(namespace string) ([]*wgtypes.Device, error) {
	client, err := c.getClient(namespace)
	if err != nil {
		return nil, err
	}
	if namespace == "" {
		return client.Devices()
	}
	var devices []*wgtypes.Device
	err = c.namespaceManager.ExecuteInNamespace(namespace, func() error {
		devices, err = client.Devices()
		return err
	})
	return devices, err
}

func shouldRefreshClient(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "file does not exist") || strings.Contains(msg, "no such file or directory")
}

func (c *NamespaceWireGuardClient) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	var lastErr error
	for namespace, client := range c.clients {
		if err := client.Close(); err != nil {
			c.logger.Error("Failed to close WireGuard client", zap.String("namespace", namespace), zap.Error(err))
			lastErr = err
		}
	}
	c.clients = make(map[string]*wgctrl.Client)
	return lastErr
}

func (c *NamespaceWireGuardClient) RemoveClient(namespace string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if client, exists := c.clients[namespace]; exists {
		err := client.Close()
		delete(c.clients, namespace)
		return err
	}
	return nil
}

func (c *NamespaceWireGuardClient) CachedClientCount() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.clients)
}
