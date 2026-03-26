//go:build linux

package core

import (
	"context"
	"fmt"
	"net"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"isoguard/internal/model"
	"isoguard/internal/pkg/routing"
	"isoguard/internal/pkg/utils"
	"isoguard/internal/pkg/veth"
	"isoguard/internal/pkg/wireguard"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

// ensureGroupInfra ensures network group infrastructure is created (idempotent).
// Each group has: Linux netns + WireGuard interface + veth pair (host <-> netns bridge).
func (o *Orchestrator) ensureGroupInfra(ctx context.Context, groupID string) (*model.Group, error) {
	if err := utils.ValidateGroupID(groupID); err != nil {
		return nil, fmt.Errorf("invalid group id: %w", err)
	}

	for _, g := range o.store.GetGroups() {
		if g.ID == groupID {
			if err := o.ensureKernelSide(ctx, &g); err != nil {
				o.logger.Warn("Kernel-side re-init partial failure", "group", groupID, "error", err)
			}
			if err := o.registerGroupResources(g); err != nil {
				o.logger.Warn("Failed to register existing group resources", "group", groupID, "error", err)
			}
			return &g, nil
		}
	}

	netID := utils.GroupNetworkID(groupID)
	nsName := "isoguard-" + netID
	ifaceName := "wg-" + netID

	nsMgr := o.wgManager.GetNamespaceManager()
	if exists, _ := nsMgr.NamespaceExists(nsName); !exists {
		if err := nsMgr.CreateNamespace(nsName); err != nil {
			return nil, fmt.Errorf("create namespace %s: %w", nsName, err)
		}
	}
	if err := enableForwardInNamespace(nsName); err != nil {
		o.logger.Warn("Failed to enable IP forwarding in namespace", "ns", nsName, "error", err)
	}

	slot, err := o.allocateGroupSlot()
	if err != nil {
		return nil, err
	}

	groupSubnet := groupSubnetForSlot(o.cfg.Network.DefaultSubnet, slot)
	bridgeHostIP := bridgeHostForSlot(slot)
	bridgeNSIP := bridgeNSForSlot(slot)

	vethCfg := &veth.VethPairConfig{
		Name1: "isoh-" + netID,
		Name2: "ison-" + netID,
		Interface1: &veth.VethInterfaceConfig{
			IPAddresses: []string{bridgeHostIP},
			Up:          true,
		},
		Interface2: &veth.VethInterfaceConfig{
			Namespace:   nsName,
			IPAddresses: []string{bridgeNSIP},
			Gateway:     strings.Split(bridgeHostIP, "/")[0],
			Up:          true,
		},
	}
	if _, err := o.vethManager.CreateVethPair(ctx, vethCfg); err != nil {
		o.logger.Warn("Veth pair setup skipped or partial", "group", groupID, "error", err)
	}

	outInterface := utils.GetDefaultRouteInterface()
	if outInterface != "" {
		if err := o.forwardManager.EnableNAT(o.cfg.Network.DefaultSubnet, outInterface); err != nil {
			o.logger.Warn("Failed to enable NAT for group", "group", groupID, "error", err)
		}
	} else {
		o.logger.Warn("Could not find default route interface, NAT setup skipped", "group", groupID)
	}

	privKey, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		return nil, fmt.Errorf("generate WireGuard key: %w", err)
	}

	listenPort := o.cfg.Network.WireguardPort + slot - 1
	wgCfg := &wireguard.DeviceConfig{
		Name:       ifaceName,
		Namespace:  nsName,
		PrivateKey: privKey.String(),
		ListenPort: listenPort,
		Address:    []string{gatewayIPCIDR(groupSubnet)},
		MTU:        o.cfg.Network.MTU,
	}
	// #region agent log
	fmt.Printf("[debug-92baff] ensureGroupInfra: creating WG device %s in ns %s with MTU=%d\n", ifaceName, nsName, o.cfg.Network.MTU)
	// #endregion
	if _, err := o.wgManager.CreateDevice(ctx, wgCfg); err != nil {
		return nil, fmt.Errorf("create WireGuard device %s: %w", ifaceName, err)
	}

	bridgeNSTargetIP := strings.Split(bridgeNSIP, "/")[0]
	if bridgeNSTargetIP == "" {
		return nil, fmt.Errorf("invalid namespace bridge ip: %s", bridgeNSIP)
	}
	if err := o.forwardManager.AddPortForward(&routing.PortForwardConfig{
		Protocol:      "udp",
		SourcePort:    listenPort,
		TargetAddress: bridgeNSTargetIP,
		TargetPort:    listenPort,
	}); err != nil {
		return nil, fmt.Errorf("setup UDP ingress forward for group %s: %w", groupID, err)
	}

	group := &model.Group{
		ID:            groupID,
		Name:          groupID,
		Subnet:        groupSubnet,
		Interface:     ifaceName,
		Namespace:     nsName,
		PrivateKey:    privKey.String(),
		PublicKey:     privKey.PublicKey().String(),
		ListenPort:    listenPort,
		BridgeHostIP:  bridgeHostIP,
		BridgeNSIP:    bridgeNSIP,
		DNSServers:    o.cfg.Network.DNSServers,
		SearchDomains: o.cfg.Network.SearchDomains,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	if err := o.store.AddGroup(group); err != nil {
		return nil, fmt.Errorf("persist group add failed: %w", err)
	}
	if err := o.store.Save(); err != nil {
		return nil, fmt.Errorf("persist group save failed: %w", err)
	}
	if err := o.registerGroupResources(*group); err != nil {
		o.logger.Warn("Failed to register created group resources", "group", groupID, "error", err)
	}

	o.logger.Info("Network group created",
		"group", groupID,
		"namespace", nsName,
		"interface", ifaceName,
		"listen_port", listenPort,
		"subnet", group.Subnet,
	)

	return group, nil
}

// ensureKernelSide recreates kernel-side network facilities after restart (does not rebuild stored data).
func (o *Orchestrator) ensureKernelSide(ctx context.Context, group *model.Group) error {
	nsMgr := o.wgManager.GetNamespaceManager()
	if exists, _ := nsMgr.NamespaceExists(group.Namespace); !exists {
		if err := nsMgr.CreateNamespace(group.Namespace); err != nil {
			return fmt.Errorf("recreate namespace: %w", err)
		}
	}
	if err := enableForwardInNamespace(group.Namespace); err != nil {
		o.logger.Warn("Failed to enable IP forwarding in namespace during recovery",
			"ns", group.Namespace, "error", err)
	}

	if _, err := o.wgManager.GetDevice(ctx, group.Interface); err != nil {
		wgCfg := &wireguard.DeviceConfig{
			Name:       group.Interface,
			Namespace:  group.Namespace,
			PrivateKey: group.PrivateKey,
			ListenPort: group.ListenPort,
			Address:    []string{gatewayIPCIDR(group.Subnet)},
			MTU:        o.cfg.Network.MTU,
		}
		// #region agent log
		fmt.Printf("[debug-92baff] ensureKernelSide: recreating WG %s in ns %s with MTU=%d\n", group.Interface, group.Namespace, o.cfg.Network.MTU)
		// #endregion
		if _, err := o.wgManager.CreateDevice(ctx, wgCfg); err != nil {
			return fmt.Errorf("recreate WireGuard device: %w", err)
		}
		o.logger.Info("WireGuard device recreated after restart", "interface", group.Interface)
	} else {
		// #region agent log
		fmt.Printf("[debug-92baff] ensureKernelSide: WG %s ALREADY EXISTS (may have old MTU!)\n", group.Interface)
		if mtuOut, mtuErr := exec.Command("ip", "netns", "exec", group.Namespace, "ip", "link", "show", group.Interface).CombinedOutput(); mtuErr == nil {
			fmt.Printf("[debug-92baff] current WG interface state: %s\n", strings.TrimSpace(string(mtuOut)))
		}
		// #endregion
	}

	netID := utils.GroupNetworkIDFromInterface(group.Interface, group.ID)
	vethHost := "isoh-" + netID
	vethNS := "ison-" + netID
	if exists, _ := o.vethManager.IsVethPairConnectedAcrossNamespaces(ctx, vethHost, "", vethNS, group.Namespace); !exists {
		o.logger.Info("Recreating veth bridge and NAT after restart", "group", group.ID)

		bridgeHostIP := group.BridgeHostIP
		bridgeNSIP := group.BridgeNSIP
		if bridgeHostIP == "" || bridgeNSIP == "" {
			slot := group.ListenPort - o.cfg.Network.WireguardPort + 1
			if slot <= 0 {
				slot = 1
			}
			bridgeHostIP = bridgeHostForSlot(slot)
			bridgeNSIP = bridgeNSForSlot(slot)
		}

		vethCfg := &veth.VethPairConfig{
			Name1: vethHost,
			Name2: vethNS,
			Interface1: &veth.VethInterfaceConfig{
				IPAddresses: []string{bridgeHostIP},
				Up:          true,
			},
			Interface2: &veth.VethInterfaceConfig{
				Namespace:   group.Namespace,
				IPAddresses: []string{bridgeNSIP},
				Gateway:     strings.Split(bridgeHostIP, "/")[0],
				Up:          true,
			},
		}
		if _, err := o.vethManager.CreateVethPair(ctx, vethCfg); err != nil {
			return fmt.Errorf("recreate veth pair: %w", err)
		}

		outInterface := utils.GetDefaultRouteInterface()
		if outInterface != "" {
			if err := o.forwardManager.EnableNAT(group.Subnet, outInterface); err != nil {
				o.logger.Warn("Failed to enable NAT during veth recovery", "group", group.ID, "error", err)
			}
		}
	}

	bridgeNSTargetIP := strings.Split(group.BridgeNSIP, "/")[0]
	if bridgeNSTargetIP == "" {
		return fmt.Errorf("invalid namespace bridge ip for group %s: %s", group.ID, group.BridgeNSIP)
	}
	if err := o.forwardManager.AddPortForward(&routing.PortForwardConfig{
		Protocol:      "udp",
		SourcePort:    group.ListenPort,
		TargetAddress: bridgeNSTargetIP,
		TargetPort:    group.ListenPort,
	}); err != nil {
		return fmt.Errorf("ensure UDP ingress forward for group %s: %w", group.ID, err)
	}

	return nil
}

func (o *Orchestrator) allocateGroupSlot() (int, error) {
	used := make(map[int]struct{})
	for _, g := range o.store.GetGroups() {
		if slot := groupSlotFromBridge(g.BridgeHostIP); slot > 0 {
			used[slot] = struct{}{}
			continue
		}
		slot := g.ListenPort - o.cfg.Network.WireguardPort + 1
		if slot > 0 {
			used[slot] = struct{}{}
		}
	}

	for slot := 1; slot <= 253; slot++ {
		if _, exists := used[slot]; !exists {
			return slot, nil
		}
	}
	return 0, fmt.Errorf("no available group slots")
}

func groupSubnetForSlot(defaultSubnet string, slot int) string {
	ip, _, err := net.ParseCIDR(defaultSubnet)
	if err != nil || ip.To4() == nil {
		return fmt.Sprintf("10.10.%d.0/24", slot)
	}
	v4 := ip.To4()
	return fmt.Sprintf("%d.%d.%d.0/24", v4[0], v4[1], slot)
}

func gatewayIPCIDR(subnet string) string {
	base := utils.BaseIPFromSubnet(subnet)
	return base + ".1/24"
}

func bridgeHostForSlot(slot int) string {
	return fmt.Sprintf("10.200.%d.1/24", slot)
}

func bridgeNSForSlot(slot int) string {
	return fmt.Sprintf("10.200.%d.2/24", slot)
}

func groupSlotFromBridge(bridgeCIDR string) int {
	if bridgeCIDR == "" {
		return 0
	}
	host := strings.Split(bridgeCIDR, "/")[0]
	ip := net.ParseIP(host)
	if ip == nil || ip.To4() == nil {
		return 0
	}
	parts := strings.Split(ip.String(), ".")
	if len(parts) != 4 {
		return 0
	}
	slot, err := strconv.Atoi(parts[2])
	if err != nil || slot <= 0 {
		return 0
	}
	return slot
}

func enableForwardInNamespace(nsName string) error {
	out, err := exec.Command("ip", "netns", "exec", nsName,
		"sysctl", "-w", "net.ipv4.ip_forward=1").CombinedOutput()
	if err != nil {
		return fmt.Errorf("sysctl in ns %s: %w (%s)", nsName, err, strings.TrimSpace(string(out)))
	}
	// #region agent log
	fmt.Printf("[debug-92baff] ip_forward enabled in ns %s\n", nsName)
	// #endregion

	if err := enableMSSClampInNamespace(nsName); err != nil {
		// #region agent log
		fmt.Printf("[debug-92baff] MSS clamp FAILED in ns %s: %v\n", nsName, err)
		// #endregion
		return fmt.Errorf("mss clamp in ns %s: %w", nsName, err)
	}
	// #region agent log
	fmt.Printf("[debug-92baff] MSS clamp OK in ns %s\n", nsName)
	// #endregion
	return nil
}

// enableMSSClampInNamespace adds iptables mangle rules inside the namespace
// to clamp TCP MSS based on the path MTU, preventing large-packet drops in
// double-hop WireGuard C2C scenarios.
func enableMSSClampInNamespace(nsName string) error {
	args := []string{
		"netns", "exec", nsName,
		"iptables", "-t", "mangle", "-C", "FORWARD",
		"-p", "tcp", "--tcp-flags", "SYN,RST", "SYN",
		"-j", "TCPMSS", "--clamp-mss-to-pmtu",
	}
	if err := exec.Command("ip", args...).Run(); err == nil {
		return nil
	}

	args[6] = "-A"
	out, err := exec.Command("ip", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("iptables TCPMSS: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}
