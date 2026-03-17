//go:build linux

package veth

import (
	"context"
	"fmt"
	nsutil "isoguard/internal/pkg/netns"
	"net"
	"strings"
	"time"

	"github.com/vishvananda/netlink"
	"github.com/vishvananda/netns"
	"go.uber.org/zap"
	"golang.org/x/sys/unix"
)

func (vm *vethManager) GetVethPair(ctx context.Context, name string) (*VethPair, error) {
	vm.vethPairsMu.RLock()
	defer vm.vethPairsMu.RUnlock()
	vethPair, exists := vm.vethPairs[name]
	if !exists {
		return nil, fmt.Errorf("veth pair %s not found", name)
	}
	updatedPair := *vethPair
	updatedPair.Interface1Status = vm.getInterfaceStatus(vethPair.Name1, "")
	updatedPair.Interface2Status = vm.getInterfaceStatus(vethPair.Name2, "")
	return &updatedPair, nil
}
func (vm *vethManager) ListVethPairs(ctx context.Context) ([]*VethPair, error) {
	vm.vethPairsMu.RLock()
	defer vm.vethPairsMu.RUnlock()
	var pairs []*VethPair
	seenIDs := make(map[string]bool)
	for _, vethPair := range vm.vethPairs {
		if seenIDs[vethPair.ID] {
			continue
		}
		seenIDs[vethPair.ID] = true
		pair := *vethPair
		pair.Interface1Status = vm.getInterfaceStatus(vethPair.Name1, "")
		pair.Interface2Status = vm.getInterfaceStatus(vethPair.Name2, "")
		pairs = append(pairs, &pair)
	}
	return pairs, nil
}
func (vm *vethManager) MoveVethToNamespace(ctx context.Context, vethName, namespace string) error {
	vm.logger.Info("Moving veth interface to namespace (without switching current process ns)",
		zap.String("veth", vethName),
		zap.String("namespace", namespace))
	link, err := netlink.LinkByName(vethName)
	if err != nil {
		return fmt.Errorf("failed to find interface %s: %w", vethName, err)
	}
	targetNS, err := netns.GetFromName(namespace)
	if err != nil {
		return fmt.Errorf("failed to get namespace %s: %w", namespace, err)
	}
	defer targetNS.Close()
	if err := netlink.LinkSetNsFd(link, int(targetNS)); err != nil {
		return fmt.Errorf("failed to move interface %s to namespace %s: %w", vethName, namespace, err)
	}
	vm.logger.Info("Veth interface moved to namespace successfully (current process ns unchanged)",
		zap.String("veth", vethName),
		zap.String("namespace", namespace))
	return nil
}
func (vm *vethManager) CreateVethPairInNamespaces(ctx context.Context, config *NamespaceVethConfig) (*NamespaceVethPair, error) {
	if config == nil {
		return nil, fmt.Errorf("namespace veth config cannot be nil")
	}
	if err := vm.validateNamespaceVethConfig(config); err != nil {
		return nil, fmt.Errorf("invalid namespace veth config: %w", err)
	}
	vm.namespaceVethPairsMu.Lock()
	defer vm.namespaceVethPairsMu.Unlock()
	pairID := generateNamespaceVethPairID(config.PairName, config.Namespace1, config.Namespace2)
	if _, exists := vm.namespaceVethPairs[pairID]; exists {
		return nil, fmt.Errorf("namespace veth pair %s already exists", pairID)
	}
	veth := &netlink.Veth{
		LinkAttrs: netlink.LinkAttrs{
			Name: config.InterfaceName1,
			MTU:  config.MTU,
		},
		PeerName: config.InterfaceName2,
	}
	if err := netlink.LinkAdd(veth); err != nil {
		return nil, fmt.Errorf("failed to create veth pair: %w", err)
	}
	if config.Namespace2 != "" {
		if err := vm.MoveVethToNamespace(ctx, config.InterfaceName2, config.Namespace2); err != nil {
			if link, err := netlink.LinkByName(config.InterfaceName1); err == nil {
				netlink.LinkDel(link)
			}
			return nil, fmt.Errorf("failed to move interface %s to namespace %s: %w", config.InterfaceName2, config.Namespace2, err)
		}
	}
	if config.Namespace1 != "" {
		if err := vm.MoveVethToNamespace(ctx, config.InterfaceName1, config.Namespace1); err != nil {
			vm.cleanupNamespaceVethPair(config)
			return nil, fmt.Errorf("failed to move interface %s to namespace %s: %w", config.InterfaceName1, config.Namespace1, err)
		}
	}
	if err := vm.configureNamespaceNetwork(config); err != nil {
		vm.cleanupNamespaceVethPair(config)
		return nil, fmt.Errorf("failed to configure network: %w", err)
	}
	namespacePair := &NamespaceVethPair{
		ID:             pairID,
		PairName:       config.PairName,
		Namespace1:     config.Namespace1,
		Namespace2:     config.Namespace2,
		InterfaceName1: config.InterfaceName1,
		InterfaceName2: config.InterfaceName2,
		Config:         config,
		Status:         VethStatusUp,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	namespacePair.Interface1 = vm.getInterfaceStatus(config.InterfaceName1, config.Namespace1)
	namespacePair.Interface2 = vm.getInterfaceStatus(config.InterfaceName2, config.Namespace2)
	vm.namespaceVethPairs[pairID] = namespacePair
	vm.logger.Info("Namespace veth pair created successfully",
		zap.String("pair_id", pairID))
	return namespacePair, nil
}
func (vm *vethManager) DeleteNamespaceVethPair(ctx context.Context, pairID string) error {
	vm.namespaceVethPairsMu.Lock()
	defer vm.namespaceVethPairsMu.Unlock()
	return vm.deleteNamespaceVethPairInternal(pairID)
}
func (vm *vethManager) deleteNamespaceVethPairInternal(pairID string) error {
	namespacePair, exists := vm.namespaceVethPairs[pairID]
	if !exists {
		return fmt.Errorf("namespace veth pair %s not found", pairID)
	}
	vm.logger.Info("Deleting namespace veth pair",
		zap.String("pair_id", pairID))
	if err := vm.deleteInterfaceInNamespace(namespacePair.InterfaceName1, namespacePair.Namespace1); err != nil {
		if err2 := vm.deleteInterfaceInNamespace(namespacePair.InterfaceName2, namespacePair.Namespace2); err2 != nil {
			vm.logger.Warn("Failed to delete both veth interfaces",
				zap.String("interface1", namespacePair.InterfaceName1),
				zap.String("interface2", namespacePair.InterfaceName2),
				zap.Error(err), zap.Error(err2))
		}
	}
	delete(vm.namespaceVethPairs, pairID)
	vm.logger.Info("Namespace veth pair deleted successfully",
		zap.String("pair_id", pairID))
	return nil
}
func (vm *vethManager) ConfigureVethInterface(ctx context.Context, config *VethInterfaceConfig) error {
	if config == nil {
		return fmt.Errorf("veth interface config cannot be nil")
	}
	return vm.configureVethInterfaceInternal("", config, config.Namespace)
}
func (vm *vethManager) configureVethInterfaceInternal(interfaceName string, config *VethInterfaceConfig, namespace string) error {
	if interfaceName == "" && len(config.IPAddresses) > 0 {
		return fmt.Errorf("interface name is required for IP configuration")
	}
	return vm.executeInNamespace(namespace, func() error {
		if interfaceName != "" {
			link, err := netlink.LinkByName(interfaceName)
			if err != nil {
				return fmt.Errorf("failed to find interface %s: %w", interfaceName, err)
			}
			if config.MAC != "" {
				mac, err := net.ParseMAC(config.MAC)
				if err != nil {
					return fmt.Errorf("invalid MAC address %s: %w", config.MAC, err)
				}
				if err := netlink.LinkSetHardwareAddr(link, mac); err != nil {
					return fmt.Errorf("failed to set MAC address: %w", err)
				}
			}
			if config.Master != "" {
				masterLink, err := netlink.LinkByName(config.Master)
				if err != nil {
					return fmt.Errorf("failed to find master interface %s: %w", config.Master, err)
				}
				if err := netlink.LinkSetMaster(link, masterLink); err != nil {
					return fmt.Errorf("failed to set master interface: %w", err)
				}
			}
			if config.Alias != "" {
				if err := netlink.LinkSetAlias(link, config.Alias); err != nil {
					return fmt.Errorf("failed to set alias: %w", err)
				}
			}
			if config.TxQueueLen > 0 {
				if err := netlink.LinkSetTxQLen(link, config.TxQueueLen); err != nil {
					return fmt.Errorf("failed to set tx queue length: %w", err)
				}
			}
			for _, ipAddr := range config.IPAddresses {
				ip, ipNet, err := net.ParseCIDR(ipAddr)
				if err != nil {
					return fmt.Errorf("invalid IP address %s: %w", ipAddr, err)
				}
				ipNet.IP = ip
				addr := &netlink.Addr{IPNet: ipNet}
				if err := netlink.AddrAdd(link, addr); err != nil {
					return fmt.Errorf("failed to add IP address %s: %w", ipAddr, err)
				}
			}
			if config.Up {
				if err := netlink.LinkSetUp(link); err != nil {
					return fmt.Errorf("failed to bring interface up: %w", err)
				}
			} else {
				if err := netlink.LinkSetDown(link); err != nil {
					return fmt.Errorf("failed to bring interface down: %w", err)
				}
			}
		}
		if config.Gateway != "" {
			gw := net.ParseIP(config.Gateway)
			if gw == nil {
				return fmt.Errorf("invalid gateway address: %s", config.Gateway)
			}
			route := &netlink.Route{
				Gw: gw,
			}
			if err := netlink.RouteAdd(route); err != nil {
				return fmt.Errorf("failed to add gateway route: %w", err)
			}
		}
		return nil
	})
}
func (vm *vethManager) SetVethUp(ctx context.Context, vethName string, namespace ...string) error {
	ns := ""
	if len(namespace) > 0 {
		ns = namespace[0]
	}
	return vm.executeInNamespace(ns, func() error {
		link, err := netlink.LinkByName(vethName)
		if err != nil {
			return fmt.Errorf("failed to find interface %s: %w", vethName, err)
		}
		if err := netlink.LinkSetUp(link); err != nil {
			return fmt.Errorf("failed to bring interface %s up: %w", vethName, err)
		}
		return nil
	})
}
func (vm *vethManager) SetVethDown(ctx context.Context, vethName string, namespace ...string) error {
	ns := ""
	if len(namespace) > 0 {
		ns = namespace[0]
	}
	return vm.executeInNamespace(ns, func() error {
		link, err := netlink.LinkByName(vethName)
		if err != nil {
			return fmt.Errorf("failed to find interface %s: %w", vethName, err)
		}
		if err := netlink.LinkSetDown(link); err != nil {
			return fmt.Errorf("failed to bring interface %s down: %w", vethName, err)
		}
		return nil
	})
}
func (vm *vethManager) IsVethPairConnected(ctx context.Context, veth1, veth2 string) (bool, error) {
	link1, err := netlink.LinkByName(veth1)
	if err != nil {
		return false, fmt.Errorf("failed to find interface %s: %w", veth1, err)
	}
	link2, err := netlink.LinkByName(veth2)
	if err != nil {
		return false, fmt.Errorf("failed to find interface %s: %w", veth2, err)
	}
	if link1.Type() != "veth" || link2.Type() != "veth" {
		return false, fmt.Errorf("both interfaces must be veth type")
	}
	veth1Link, ok := link1.(*netlink.Veth)
	if !ok {
		return false, fmt.Errorf("failed to cast %s to veth", veth1)
	}
	return veth1Link.PeerName == veth2, nil
}
func (vm *vethManager) IsVethPairConnectedAcrossNamespaces(ctx context.Context, veth1, namespace1, veth2, namespace2 string) (bool, error) {
	var link1 netlink.Link
	var err error
	err = vm.executeInNamespace(namespace1, func() error {
		link1, err = netlink.LinkByName(veth1)
		return err
	})
	if err != nil {
		return false, fmt.Errorf("failed to find interface %s in namespace %s: %w", veth1, namespace1, err)
	}
	var link2 netlink.Link
	err = vm.executeInNamespace(namespace2, func() error {
		link2, err = netlink.LinkByName(veth2)
		return err
	})
	if err != nil {
		return false, fmt.Errorf("failed to find interface %s in namespace %s: %w", veth2, namespace2, err)
	}
	if link1.Type() != "veth" || link2.Type() != "veth" {
		return false, fmt.Errorf("both interfaces must be veth type")
	}
	attrs1 := link1.Attrs()
	attrs2 := link2.Attrs()
	_, ok := link1.(*netlink.Veth)
	if !ok {
		return false, fmt.Errorf("failed to cast %s to veth", veth1)
	}
	_, ok = link2.(*netlink.Veth)
	if !ok {
		return false, fmt.Errorf("failed to cast %s to veth", veth2)
	}
	if attrs1.MTU != attrs2.MTU {
		vm.logger.Warn("Veth pair MTU mismatch",
			zap.String("veth1", veth1), zap.Int("mtu1", attrs1.MTU),
			zap.String("veth2", veth2), zap.Int("mtu2", attrs2.MTU))
		return false, nil
	}
	if attrs1.Flags&net.FlagUp == 0 || attrs2.Flags&net.FlagUp == 0 {
		vm.logger.Warn("One or both veth interfaces are down",
			zap.String("veth1", veth1), zap.Bool("up1", attrs1.Flags&net.FlagUp != 0),
			zap.String("veth2", veth2), zap.Bool("up2", attrs2.Flags&net.FlagUp != 0))
		return false, nil
	}
	vm.logger.Debug("Veth pair connectivity check passed",
		zap.String("veth1", veth1), zap.String("namespace1", namespace1),
		zap.String("veth2", veth2), zap.String("namespace2", namespace2))
	return true, nil
}
func (vm *vethManager) GetVethStatus(ctx context.Context, vethName string, namespace ...string) (*VethStatusInfo, error) {
	ns := ""
	if len(namespace) > 0 {
		ns = namespace[0]
	}
	interfaceStatus := vm.getInterfaceStatus(vethName, ns)
	if interfaceStatus == nil {
		return nil, fmt.Errorf("interface %s not found", vethName)
	}
	vethStatus := &VethStatusInfo{
		Name:      vethName,
		Namespace: ns,
		Interface: interfaceStatus,
		UpdatedAt: time.Now(),
	}
	return vethStatus, nil
}
func (vm *vethManager) executeInNamespace(namespace string, fn func() error) error {
	return nsutil.Execute(namespace, fn)
}
func (vm *vethManager) getInterfaceStatus(interfaceName, namespace string) *InterfaceStatus {
	var status *InterfaceStatus
	err := vm.executeInNamespace(namespace, func() error {
		link, err := netlink.LinkByName(interfaceName)
		if err != nil {
			return err
		}
		attrs := link.Attrs()
		status = &InterfaceStatus{
			Name:      attrs.Name,
			Index:     attrs.Index,
			MTU:       attrs.MTU,
			MAC:       attrs.HardwareAddr.String(),
			Type:      link.Type(),
			Namespace: namespace,
			LastSeen:  time.Now(),
		}
		if attrs.Flags&net.FlagUp != 0 {
			status.State = "UP"
		} else {
			status.State = "DOWN"
		}
		status.Flags = []string{}
		if attrs.Flags&net.FlagUp != 0 {
			status.Flags = append(status.Flags, "UP")
		}
		if attrs.Flags&net.FlagLoopback != 0 {
			status.Flags = append(status.Flags, "LOOPBACK")
		}
		if attrs.Flags&net.FlagBroadcast != 0 {
			status.Flags = append(status.Flags, "BROADCAST")
		}
		if attrs.Flags&net.FlagMulticast != 0 {
			status.Flags = append(status.Flags, "MULTICAST")
		}
		addrs, err := netlink.AddrList(link, unix.AF_UNSPEC)
		if err == nil {
			for _, addr := range addrs {
				status.IPAddresses = append(status.IPAddresses, addr.IPNet.String())
			}
		}
		if attrs.MasterIndex > 0 {
			if masterLink, err := netlink.LinkByIndex(attrs.MasterIndex); err == nil {
				status.Master = masterLink.Attrs().Name
			}
		}
		if stats := attrs.Statistics; stats != nil {
			status.Statistics = &InterfaceStats{
				RxPackets: stats.RxPackets,
				RxBytes:   stats.RxBytes,
				RxErrors:  stats.RxErrors,
				RxDropped: stats.RxDropped,
				TxPackets: stats.TxPackets,
				TxBytes:   stats.TxBytes,
				TxErrors:  stats.TxErrors,
				TxDropped: stats.TxDropped,
			}
		}
		return nil
	})
	if err != nil {
		return nil
	}
	return status
}
func (vm *vethManager) deleteInterfaceInNamespace(interfaceName, namespace string) error {
	return vm.executeInNamespace(namespace, func() error {
		link, err := netlink.LinkByName(interfaceName)
		if err != nil {
			return fmt.Errorf("failed to find interface %s: %w", interfaceName, err)
		}
		if err := netlink.LinkDel(link); err != nil {
			return fmt.Errorf("failed to delete interface %s: %w", interfaceName, err)
		}
		return nil
	})
}
func (vm *vethManager) validateVethPairConfig(config *VethPairConfig) error {
	if config.Name1 == "" || config.Name2 == "" {
		return fmt.Errorf("both veth names must be specified")
	}
	if config.Name1 == config.Name2 {
		return fmt.Errorf("veth names must be different")
	}
	if len(config.Name1) > 15 || len(config.Name2) > 15 {
		return fmt.Errorf("interface names must be 15 characters or less")
	}
	if config.MTU <= 0 {
		config.MTU = 1500
	} else if config.MTU < 68 {
		return fmt.Errorf("MTU too small: %d (minimum 68)", config.MTU)
	} else if config.MTU > 65536 {
		return fmt.Errorf("MTU too large: %d (maximum 65536)", config.MTU)
	}
	if config.Interface1 != nil {
		if err := vm.validateVethInterfaceConfig(config.Interface1, "interface1"); err != nil {
			return err
		}
	}
	if config.Interface2 != nil {
		if err := vm.validateVethInterfaceConfig(config.Interface2, "interface2"); err != nil {
			return err
		}
	}
	return nil
}
func (vm *vethManager) validateVethInterfaceConfig(config *VethInterfaceConfig, configName string) error {
	for i, ipAddr := range config.IPAddresses {
		if _, _, err := net.ParseCIDR(ipAddr); err != nil {
			return fmt.Errorf("invalid IP address %d in %s: %s", i+1, configName, ipAddr)
		}
	}
	if config.Gateway != "" {
		if ip := net.ParseIP(config.Gateway); ip == nil {
			return fmt.Errorf("invalid gateway address in %s: %s", configName, config.Gateway)
		}
	}
	if config.MAC != "" {
		if _, err := net.ParseMAC(config.MAC); err != nil {
			return fmt.Errorf("invalid MAC address in %s: %s", configName, config.MAC)
		}
	}
	if config.Namespace != "" && len(config.Namespace) > 255 {
		return fmt.Errorf("namespace name too long in %s: %d characters (maximum 255)", configName, len(config.Namespace))
	}
	if config.TxQueueLen < 0 || config.TxQueueLen > 10000 {
		return fmt.Errorf("invalid TxQueueLen in %s: %d (valid range: 0-10000)", configName, config.TxQueueLen)
	}
	return nil
}
func (vm *vethManager) validateNamespaceVethConfig(config *NamespaceVethConfig) error {
	if config.PairName == "" {
		return fmt.Errorf("pair name must be specified")
	}
	if config.InterfaceName1 == "" || config.InterfaceName2 == "" {
		return fmt.Errorf("both interface names must be specified")
	}
	if config.InterfaceName1 == config.InterfaceName2 {
		return fmt.Errorf("interface names must be different")
	}
	if len(config.InterfaceName1) > 15 || len(config.InterfaceName2) > 15 {
		return fmt.Errorf("interface names must be 15 characters or less")
	}
	if config.MTU <= 0 {
		config.MTU = 1500
	} else if config.MTU < 68 {
		return fmt.Errorf("MTU too small: %d (minimum 68)", config.MTU)
	} else if config.MTU > 65536 {
		return fmt.Errorf("MTU too large: %d (maximum 65536)", config.MTU)
	}
	if config.Namespace1 != "" && len(config.Namespace1) > 255 {
		return fmt.Errorf("namespace1 name too long: %d characters (maximum 255)", len(config.Namespace1))
	}
	if config.Namespace2 != "" && len(config.Namespace2) > 255 {
		return fmt.Errorf("namespace2 name too long: %d characters (maximum 255)", len(config.Namespace2))
	}
	if config.Network1 != nil {
		if err := vm.validateNetworkConfig(config.Network1, "network1"); err != nil {
			return err
		}
	}
	if config.Network2 != nil {
		if err := vm.validateNetworkConfig(config.Network2, "network2"); err != nil {
			return err
		}
	}
	return nil
}
func (vm *vethManager) validateNetworkConfig(config *NamespaceNetworkConfig, configName string) error {
	if config.IPAddress != "" {
		if _, _, err := net.ParseCIDR(config.IPAddress); err != nil {
			return fmt.Errorf("invalid IP address in %s: %s", configName, config.IPAddress)
		}
	}
	if config.Gateway != "" {
		if ip := net.ParseIP(config.Gateway); ip == nil {
			return fmt.Errorf("invalid gateway address in %s: %s", configName, config.Gateway)
		}
	}
	for i, dns := range config.DNS {
		if ip := net.ParseIP(dns); ip == nil {
			return fmt.Errorf("invalid DNS address %d in %s: %s", i+1, configName, dns)
		}
	}
	for i, route := range config.Routes {
		parts := strings.Split(route, " via ")
		if len(parts) != 2 {
			return fmt.Errorf("invalid route format %d in %s: %s (expected 'destination via gateway')", i+1, configName, route)
		}
		if _, _, err := net.ParseCIDR(parts[0]); err != nil {
			return fmt.Errorf("invalid route destination %d in %s: %s", i+1, configName, parts[0])
		}
		if ip := net.ParseIP(parts[1]); ip == nil {
			return fmt.Errorf("invalid route gateway %d in %s: %s", i+1, configName, parts[1])
		}
	}
	return nil
}
func (vm *vethManager) configureNamespaceNetwork(config *NamespaceVethConfig) error {
	if config.Network2 != nil {
		if err := vm.configureNetworkInNamespace(config.InterfaceName2, config.Network2, config.Namespace2); err != nil {
			return fmt.Errorf("failed to configure network2: %w", err)
		}
	}
	if config.Network1 != nil {
		if err := vm.configureNetworkInNamespace(config.InterfaceName1, config.Network1, config.Namespace1); err != nil {
			return fmt.Errorf("failed to configure network1: %w", err)
		}
	}
	return nil
}
func (vm *vethManager) configureNetworkInNamespace(interfaceName string, networkConfig *NamespaceNetworkConfig, namespace string) error {
	vm.logger.Debug("Configuring network in namespace",
		zap.String("interface", interfaceName),
		zap.String("namespace", namespace),
		zap.String("ip", networkConfig.IPAddress))
	return vm.executeInNamespace(namespace, func() error {
		link, err := netlink.LinkByName(interfaceName)
		if err != nil {
			vm.logger.Error("Failed to find interface in namespace",
				zap.String("interface", interfaceName),
				zap.String("namespace", namespace),
				zap.Error(err))
			return fmt.Errorf("failed to find interface %s: %w", interfaceName, err)
		}
		vm.logger.Debug("Found interface",
			zap.String("interface", interfaceName),
			zap.String("namespace", namespace),
			zap.Int("index", link.Attrs().Index))
		if err := netlink.LinkSetUp(link); err != nil {
			return fmt.Errorf("failed to bring interface up: %w", err)
		}
		time.Sleep(500 * time.Millisecond)
		link, err = netlink.LinkByName(interfaceName)
		if err != nil {
			return fmt.Errorf("interface disappeared after bringing up: %w", err)
		}
		if networkConfig.IPAddress != "" {
			ip, ipNet, err := net.ParseCIDR(networkConfig.IPAddress)
			if err != nil {
				return fmt.Errorf("invalid IP address %s: %w", networkConfig.IPAddress, err)
			}
			ipNet.IP = ip
			addr := &netlink.Addr{IPNet: ipNet}
			if err := netlink.AddrAdd(link, addr); err != nil {
				return fmt.Errorf("failed to add IP address: %w", err)
			}
		}
		if networkConfig.Gateway != "" {
			gw := net.ParseIP(networkConfig.Gateway)
			if gw == nil {
				return fmt.Errorf("invalid gateway address: %s", networkConfig.Gateway)
			}
			route := &netlink.Route{
				Gw:        gw,
				LinkIndex: link.Attrs().Index,
			}
			if err := netlink.RouteAdd(route); err != nil {
				return fmt.Errorf("failed to add gateway route: %w", err)
			}
		}
		for _, routeStr := range networkConfig.Routes {
			parts := strings.Split(routeStr, " via ")
			if len(parts) != 2 {
				continue
			}
			_, dst, err := net.ParseCIDR(parts[0])
			if err != nil {
				continue
			}
			gw := net.ParseIP(parts[1])
			if gw == nil {
				continue
			}
			route := &netlink.Route{
				Dst:       dst,
				Gw:        gw,
				LinkIndex: link.Attrs().Index,
			}
			if err := netlink.RouteAdd(route); err != nil {
				vm.logger.Warn("Failed to add route",
					zap.String("route", routeStr), zap.Error(err))
			}
		}
		return nil
	})
}
func (vm *vethManager) cleanupNamespaceVethPair(config *NamespaceVethConfig) {
	vm.deleteInterfaceInNamespace(config.InterfaceName1, config.Namespace1)
	vm.deleteInterfaceInNamespace(config.InterfaceName2, config.Namespace2)
}
func (vm *vethManager) cleanupOrphanVethInterfaces() {
	links, err := netlink.LinkList()
	if err != nil {
		vm.logger.Error("Failed to list links for cleanup", zap.Error(err))
		return
	}
	orphanCount := 0
	for _, link := range links {
		if link.Type() != "veth" {
			continue
		}
		vm.vethPairsMu.RLock()
		_, managed := vm.vethPairs[link.Attrs().Name]
		vm.vethPairsMu.RUnlock()
		if !managed {
			if vm.isOrphanInterface(link) {
				vm.logger.Info("Cleaning up orphan veth interface",
					zap.String("interface", link.Attrs().Name))
				if err := netlink.LinkDel(link); err != nil {
					vm.logger.Warn("Failed to delete orphan interface",
						zap.String("interface", link.Attrs().Name), zap.Error(err))
				} else {
					orphanCount++
				}
			}
		}
	}
	if orphanCount > 0 {
		vm.logger.Info("Cleaned up orphan veth interfaces", zap.Int("count", orphanCount))
	}
}
func (vm *vethManager) isOrphanInterface(link netlink.Link) bool {
	return false
}
func generateNamespaceVethPairID(pairName, namespace1, namespace2 string) string {
	return fmt.Sprintf("%s-%s-%s-%d", pairName, namespace1, namespace2, time.Now().Unix())
}
