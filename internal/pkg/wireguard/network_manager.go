//go:build linux

package wireguard

import (
	"fmt"
	nsutil "isoguard/internal/pkg/netns"
	"net"

	"github.com/vishvananda/netlink"
)

type NetworkManager interface {
	CreateInterface(name string) error
	DeleteInterface(name string) error
	InterfaceExists(name string) (bool, error)
	CreateInterfaceInNamespace(name, namespace string) error
	DeleteInterfaceInNamespace(name, namespace string) error
	AddAddress(interfaceName string, address string) error
	RemoveAddress(interfaceName string, address string) error
	AddAddressInNamespace(interfaceName, address, namespace string) error
	RemoveAddressInNamespace(interfaceName, address, namespace string) error
	SetInterfaceUp(name string) error
	SetInterfaceDown(name string) error
	SetInterfaceUpInNamespace(name, namespace string) error
	SetInterfaceDownInNamespace(name, namespace string) error
	SetMTU(name string, mtu int) error
	SetMTUInNamespace(name string, mtu int, namespace string) error
	SetNamespaceManager(nm nsutil.Manager)
}
type networkManager struct {
	namespaceManager nsutil.Manager
}

func NewNetworkManager() NetworkManager {
	return &networkManager{}
}
func (nm *networkManager) CreateInterface(name string) error {
	exists, err := nm.InterfaceExists(name)
	if err != nil {
		return fmt.Errorf("failed to check interface existence: %w", err)
	}
	if exists {
		return fmt.Errorf("interface %s already exists", name)
	}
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
func (nm *networkManager) DeleteInterface(name string) error {
	link, err := netlink.LinkByName(name)
	if err != nil {
		if _, ok := err.(netlink.LinkNotFoundError); ok {
			return nil
		}
		return fmt.Errorf("failed to find interface %s: %w", name, err)
	}
	if err := netlink.LinkDel(link); err != nil {
		return fmt.Errorf("failed to delete interface %s: %w", name, err)
	}
	return nil
}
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
func (nm *networkManager) AddAddress(interfaceName string, address string) error {
	link, err := netlink.LinkByName(interfaceName)
	if err != nil {
		return fmt.Errorf("failed to find interface %s: %w", interfaceName, err)
	}
	ip, ipNet, err := net.ParseCIDR(address)
	if err != nil {
		ip = net.ParseIP(address)
		if ip == nil {
			return fmt.Errorf("invalid IP address: %s", address)
		}
		if ip.To4() != nil {
			ipNet = &net.IPNet{IP: ip, Mask: net.CIDRMask(32, 32)}
		} else {
			ipNet = &net.IPNet{IP: ip, Mask: net.CIDRMask(128, 128)}
		}
	} else {
		ipNet.IP = ip
	}
	addr := &netlink.Addr{
		IPNet: ipNet,
	}
	if err := netlink.AddrAdd(link, addr); err != nil {
		return fmt.Errorf("failed to add address %s to interface %s: %w", address, interfaceName, err)
	}
	return nil
}
func (nm *networkManager) RemoveAddress(interfaceName string, address string) error {
	link, err := netlink.LinkByName(interfaceName)
	if err != nil {
		return fmt.Errorf("failed to find interface %s: %w", interfaceName, err)
	}
	_, ipNet, err := net.ParseCIDR(address)
	if err != nil {
		return fmt.Errorf("invalid IP address: %s", address)
	}
	addr := &netlink.Addr{
		IPNet: ipNet,
	}
	if err := netlink.AddrDel(link, addr); err != nil {
		return fmt.Errorf("failed to remove address %s from interface %s: %w", address, interfaceName, err)
	}
	return nil
}
func (nm *networkManager) SetInterfaceUp(name string) error {
	link, err := netlink.LinkByName(name)
	if err != nil {
		return fmt.Errorf("failed to find interface %s: %w", name, err)
	}
	if err := netlink.LinkSetUp(link); err != nil {
		return fmt.Errorf("failed to set interface %s up: %w", name, err)
	}
	return nil
}
func (nm *networkManager) SetInterfaceDown(name string) error {
	link, err := netlink.LinkByName(name)
	if err != nil {
		return fmt.Errorf("failed to find interface %s: %w", name, err)
	}
	if err := netlink.LinkSetDown(link); err != nil {
		return fmt.Errorf("failed to set interface %s down: %w", name, err)
	}
	return nil
}
func (nm *networkManager) SetMTU(name string, mtu int) error {
	link, err := netlink.LinkByName(name)
	if err != nil {
		return fmt.Errorf("failed to find interface %s: %w", name, err)
	}
	if err := netlink.LinkSetMTU(link, mtu); err != nil {
		return fmt.Errorf("failed to set MTU %d for interface %s: %w", mtu, name, err)
	}
	return nil
}
func (nm *networkManager) SetNamespaceManager(nsm nsutil.Manager) {
	nm.namespaceManager = nsm
}
func (nm *networkManager) CreateInterfaceInNamespace(name, namespace string) error {
	if nm.namespaceManager == nil {
		return fmt.Errorf("namespace manager not set")
	}
	return nm.namespaceManager.ExecuteInNamespace(namespace, func() error {
		return nm.CreateInterface(name)
	})
}
func (nm *networkManager) DeleteInterfaceInNamespace(name, namespace string) error {
	if nm.namespaceManager == nil {
		return fmt.Errorf("namespace manager not set")
	}
	return nm.namespaceManager.ExecuteInNamespace(namespace, func() error {
		return nm.DeleteInterface(name)
	})
}
func (nm *networkManager) AddAddressInNamespace(interfaceName, address, namespace string) error {
	if nm.namespaceManager == nil {
		return fmt.Errorf("namespace manager not set")
	}
	return nm.namespaceManager.ExecuteInNamespace(namespace, func() error {
		return nm.AddAddress(interfaceName, address)
	})
}
func (nm *networkManager) RemoveAddressInNamespace(interfaceName, address, namespace string) error {
	if nm.namespaceManager == nil {
		return fmt.Errorf("namespace manager not set")
	}
	return nm.namespaceManager.ExecuteInNamespace(namespace, func() error {
		return nm.RemoveAddress(interfaceName, address)
	})
}
func (nm *networkManager) SetInterfaceUpInNamespace(name, namespace string) error {
	if nm.namespaceManager == nil {
		return fmt.Errorf("namespace manager not set")
	}
	return nm.namespaceManager.ExecuteInNamespace(namespace, func() error {
		return nm.SetInterfaceUp(name)
	})
}
func (nm *networkManager) SetInterfaceDownInNamespace(name, namespace string) error {
	if nm.namespaceManager == nil {
		return fmt.Errorf("namespace manager not set")
	}
	return nm.namespaceManager.ExecuteInNamespace(namespace, func() error {
		return nm.SetInterfaceDown(name)
	})
}
func (nm *networkManager) SetMTUInNamespace(name string, mtu int, namespace string) error {
	if nm.namespaceManager == nil {
		return fmt.Errorf("namespace manager not set")
	}
	return nm.namespaceManager.ExecuteInNamespace(namespace, func() error {
		return nm.SetMTU(name, mtu)
	})
}
