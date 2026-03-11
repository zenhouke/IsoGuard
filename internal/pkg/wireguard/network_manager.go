//go:build linux

package wireguard

import (
	"fmt"
	"net"

	"github.com/vishvananda/netlink"
)

// NetworkManager 网络接口管理器
type NetworkManager interface {
	// 接口管理
	CreateInterface(name string) error
	DeleteInterface(name string) error
	InterfaceExists(name string) (bool, error)

	// 接口管理（带命名空间支持）
	CreateInterfaceInNamespace(name, namespace string) error
	DeleteInterfaceInNamespace(name, namespace string) error

	// IP地址管理
	AddAddress(interfaceName string, address string) error
	RemoveAddress(interfaceName string, address string) error

	// IP地址管理（带命名空间支持）
	AddAddressInNamespace(interfaceName, address, namespace string) error
	RemoveAddressInNamespace(interfaceName, address, namespace string) error

	// 接口状态管理
	SetInterfaceUp(name string) error
	SetInterfaceDown(name string) error

	// 接口状态管理（带命名空间支持）
	SetInterfaceUpInNamespace(name, namespace string) error
	SetInterfaceDownInNamespace(name, namespace string) error

	// MTU管理
	SetMTU(name string, mtu int) error

	// MTU管理（带命名空间支持）
	SetMTUInNamespace(name string, mtu int, namespace string) error

	// 设置命名空间管理器
	SetNamespaceManager(nm NamespaceManager)
}

// networkManager 网络管理器实现
type networkManager struct {
	namespaceManager NamespaceManager
}

// NewNetworkManager 创建新的网络管理器
func NewNetworkManager() NetworkManager {
	return &networkManager{}
}

// CreateInterface 创建 WireGuard 网络接口
func (nm *networkManager) CreateInterface(name string) error {
	// 检查接口是否已存在
	exists, err := nm.InterfaceExists(name)
	if err != nil {
		return fmt.Errorf("failed to check interface existence: %w", err)
	}

	if exists {
		return fmt.Errorf("interface %s already exists", name)
	}

	// 创建 WireGuard 接口
	attrs := netlink.LinkAttrs{
		Name: name,
	}

	link := &netlink.GenericLink{
		LinkAttrs: attrs,
		LinkType:  "wireguard",
	}

	if err := netlink.LinkAdd(link); err != nil {
		return fmt.Errorf("failed to create WireGuard interface %s: %w", name, err)
	}

	return nil
}

// DeleteInterface 删除 WireGuard 网络接口
func (nm *networkManager) DeleteInterface(name string) error {
	// 获取接口
	link, err := netlink.LinkByName(name)
	if err != nil {
		if _, ok := err.(netlink.LinkNotFoundError); ok {
			// 接口不存在，认为删除成功
			return nil
		}
		return fmt.Errorf("failed to find interface %s: %w", name, err)
	}

	// 删除接口
	if err := netlink.LinkDel(link); err != nil {
		return fmt.Errorf("failed to delete interface %s: %w", name, err)
	}

	return nil
}

// InterfaceExists 检查接口是否存在
func (nm *networkManager) InterfaceExists(name string) (bool, error) {
	_, err := netlink.LinkByName(name)
	if err != nil {
		if _, ok := err.(netlink.LinkNotFoundError); ok {
			return false, nil
		}
		return false, fmt.Errorf("failed to check interface %s: %w", name, err)
	}
	return true, nil
}

// AddAddress 为接口添加 IP 地址
func (nm *networkManager) AddAddress(interfaceName string, address string) error {
	// 获取接口
	link, err := netlink.LinkByName(interfaceName)
	if err != nil {
		return fmt.Errorf("failed to find interface %s: %w", interfaceName, err)
	}

	// 解析地址
	ip, ipNet, err := net.ParseCIDR(address)
	if err != nil {
		// 尝试解析为单个IP地址
		ip = net.ParseIP(address)
		if ip == nil {
			return fmt.Errorf("invalid IP address: %s", address)
		}
		// 为单个IP设置默认掩码
		if ip.To4() != nil {
			ipNet = &net.IPNet{IP: ip, Mask: net.CIDRMask(32, 32)} // IPv4
		} else {
			ipNet = &net.IPNet{IP: ip, Mask: net.CIDRMask(128, 128)} // IPv6
		}
	} else {
		// ParseCIDR 成功，但需要使用原始IP地址而不是网络地址
		ipNet.IP = ip
	}

	// 创建地址对象
	addr := &netlink.Addr{
		IPNet: ipNet,
	}

	// 添加地址
	if err := netlink.AddrAdd(link, addr); err != nil {
		return fmt.Errorf("failed to add address %s to interface %s: %w", address, interfaceName, err)
	}

	return nil
}

// RemoveAddress 从接口移除 IP 地址
func (nm *networkManager) RemoveAddress(interfaceName string, address string) error {
	// 获取接口
	link, err := netlink.LinkByName(interfaceName)
	if err != nil {
		return fmt.Errorf("failed to find interface %s: %w", interfaceName, err)
	}

	// 解析地址
	_, ipNet, err := net.ParseCIDR(address)
	if err != nil {
		return fmt.Errorf("invalid IP address: %s", address)
	}

	// 创建地址对象
	addr := &netlink.Addr{
		IPNet: ipNet,
	}

	// 移除地址
	if err := netlink.AddrDel(link, addr); err != nil {
		return fmt.Errorf("failed to remove address %s from interface %s: %w", address, interfaceName, err)
	}

	return nil
}

// SetInterfaceUp 启动接口
func (nm *networkManager) SetInterfaceUp(name string) error {
	// 获取接口
	link, err := netlink.LinkByName(name)
	if err != nil {
		return fmt.Errorf("failed to find interface %s: %w", name, err)
	}

	// 启动接口
	if err := netlink.LinkSetUp(link); err != nil {
		return fmt.Errorf("failed to set interface %s up: %w", name, err)
	}

	return nil
}

// SetInterfaceDown 关闭接口
func (nm *networkManager) SetInterfaceDown(name string) error {
	// 获取接口
	link, err := netlink.LinkByName(name)
	if err != nil {
		return fmt.Errorf("failed to find interface %s: %w", name, err)
	}

	// 关闭接口
	if err := netlink.LinkSetDown(link); err != nil {
		return fmt.Errorf("failed to set interface %s down: %w", name, err)
	}

	return nil
}

// SetMTU 设置接口 MTU
func (nm *networkManager) SetMTU(name string, mtu int) error {
	// 获取接口
	link, err := netlink.LinkByName(name)
	if err != nil {
		return fmt.Errorf("failed to find interface %s: %w", name, err)
	}

	// 设置 MTU
	if err := netlink.LinkSetMTU(link, mtu); err != nil {
		return fmt.Errorf("failed to set MTU %d for interface %s: %w", mtu, name, err)
	}

	return nil
}

// SetNamespaceManager 设置命名空间管理器
func (nm *networkManager) SetNamespaceManager(nsm NamespaceManager) {
	nm.namespaceManager = nsm
}

// CreateInterfaceInNamespace 在指定命名空间中创建接口
func (nm *networkManager) CreateInterfaceInNamespace(name, namespace string) error {
	if nm.namespaceManager == nil {
		return fmt.Errorf("namespace manager not set")
	}

	return nm.namespaceManager.ExecuteInNamespace(namespace, func() error {
		return nm.CreateInterface(name)
	})
}

// DeleteInterfaceInNamespace 在指定命名空间中删除接口
func (nm *networkManager) DeleteInterfaceInNamespace(name, namespace string) error {
	if nm.namespaceManager == nil {
		return fmt.Errorf("namespace manager not set")
	}

	return nm.namespaceManager.ExecuteInNamespace(namespace, func() error {
		return nm.DeleteInterface(name)
	})
}

// AddAddressInNamespace 在指定命名空间中为接口添加IP地址
func (nm *networkManager) AddAddressInNamespace(interfaceName, address, namespace string) error {
	if nm.namespaceManager == nil {
		return fmt.Errorf("namespace manager not set")
	}

	return nm.namespaceManager.ExecuteInNamespace(namespace, func() error {
		return nm.AddAddress(interfaceName, address)
	})
}

// RemoveAddressInNamespace 在指定命名空间中从接口移除IP地址
func (nm *networkManager) RemoveAddressInNamespace(interfaceName, address, namespace string) error {
	if nm.namespaceManager == nil {
		return fmt.Errorf("namespace manager not set")
	}

	return nm.namespaceManager.ExecuteInNamespace(namespace, func() error {
		return nm.RemoveAddress(interfaceName, address)
	})
}

// SetInterfaceUpInNamespace 在指定命名空间中启动接口
func (nm *networkManager) SetInterfaceUpInNamespace(name, namespace string) error {
	if nm.namespaceManager == nil {
		return fmt.Errorf("namespace manager not set")
	}

	return nm.namespaceManager.ExecuteInNamespace(namespace, func() error {
		return nm.SetInterfaceUp(name)
	})
}

// SetInterfaceDownInNamespace 在指定命名空间中关闭接口
func (nm *networkManager) SetInterfaceDownInNamespace(name, namespace string) error {
	if nm.namespaceManager == nil {
		return fmt.Errorf("namespace manager not set")
	}

	return nm.namespaceManager.ExecuteInNamespace(namespace, func() error {
		return nm.SetInterfaceDown(name)
	})
}

// SetMTUInNamespace 在指定命名空间中设置接口MTU
func (nm *networkManager) SetMTUInNamespace(name string, mtu int, namespace string) error {
	if nm.namespaceManager == nil {
		return fmt.Errorf("namespace manager not set")
	}

	return nm.namespaceManager.ExecuteInNamespace(namespace, func() error {
		return nm.SetMTU(name, mtu)
	})
}
