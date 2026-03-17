package tunnel

import (
	"fmt"
	"net"
	"time"

	"github.com/vishvananda/netlink"
	"golang.zx2c4.com/wireguard/wgctrl"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

type linuxManager struct {
	ifaceName string
	client    *wgctrl.Client
}

func New() (Manager, error) {
	client, err := wgctrl.New()
	if err != nil {
		return nil, fmt.Errorf("create wgctrl client: %w (ensure WireGuard kernel module is loaded)", err)
	}
	return &linuxManager{client: client}, nil
}

func (m *linuxManager) Setup(cfg *Config) error {
	m.ifaceName = cfg.InterfaceName
	if err := m.ensureClient(); err != nil {
		return err
	}

	if _, err := netlink.LinkByName(cfg.InterfaceName); err != nil {
		wgLink := &netlink.GenericLink{
			LinkAttrs: netlink.LinkAttrs{Name: cfg.InterfaceName, MTU: cfg.MTU},
			LinkType:  "wireguard",
		}
		if err := netlink.LinkAdd(wgLink); err != nil {
			return fmt.Errorf("create WireGuard interface %s: %w", cfg.InterfaceName, err)
		}
	}
	link, err := netlink.LinkByName(cfg.InterfaceName)
	if err != nil {
		return fmt.Errorf("get interface %s: %w", cfg.InterfaceName, err)
	}

	privKey, err := wgtypes.ParseKey(cfg.PrivateKey)
	if err != nil {
		return fmt.Errorf("parse private key: %w", err)
	}
	peerPubKey, err := wgtypes.ParseKey(cfg.ServerPublicKey)
	if err != nil {
		return fmt.Errorf("parse server public key: %w", err)
	}

	allowedIPs := make([]net.IPNet, 0, len(cfg.AllowedIPs))
	for _, cidr := range cfg.AllowedIPs {
		_, ipNet, err := net.ParseCIDR(cidr)
		if err != nil {
			return fmt.Errorf("parse allowed IP %q: %w", cidr, err)
		}
		allowedIPs = append(allowedIPs, *ipNet)
	}

	endpoint, err := net.ResolveUDPAddr("udp", cfg.ServerEndpoint)
	if err != nil {
		return fmt.Errorf("resolve server endpoint %q: %w", cfg.ServerEndpoint, err)
	}
	keepalive := time.Duration(cfg.Keepalive) * time.Second

	wgCfg := wgtypes.Config{
		PrivateKey:   &privKey,
		ReplacePeers: true,
		Peers: []wgtypes.PeerConfig{
			{
				PublicKey:                   peerPubKey,
				Endpoint:                    endpoint,
				AllowedIPs:                  allowedIPs,
				PersistentKeepaliveInterval: &keepalive,
				ReplaceAllowedIPs:           true,
			},
		},
	}
	if err := m.client.ConfigureDevice(cfg.InterfaceName, wgCfg); err != nil {
		return fmt.Errorf("configure WireGuard device: %w", err)
	}

	addr, err := netlink.ParseAddr(cfg.VirtualIP)
	if err != nil {
		return fmt.Errorf("parse virtual IP %q: %w", cfg.VirtualIP, err)
	}

	if addrs, _ := netlink.AddrList(link, netlink.FAMILY_ALL); len(addrs) > 0 {
		for _, a := range addrs {
			_ = netlink.AddrDel(link, &a)
		}
	}
	if err := netlink.AddrAdd(link, addr); err != nil {
		return fmt.Errorf("assign virtual IP %s: %w", cfg.VirtualIP, err)
	}

	if err := netlink.LinkSetUp(link); err != nil {
		return fmt.Errorf("bring up interface %s: %w", cfg.InterfaceName, err)
	}

	for _, cidr := range cfg.AllowedIPs {
		_, dst, err := net.ParseCIDR(cidr)
		if err != nil {
			continue
		}
		route := &netlink.Route{
			LinkIndex: link.Attrs().Index,
			Dst:       dst,
		}

		_ = netlink.RouteAdd(route)
	}
	return nil
}

func (m *linuxManager) Teardown() error {
	if m.ifaceName == "" {
		return nil
	}
	link, err := netlink.LinkByName(m.ifaceName)
	if err != nil {
		return nil
	}
	if err := netlink.LinkDel(link); err != nil {
		return fmt.Errorf("delete interface %s: %w", m.ifaceName, err)
	}
	if m.client != nil {
		_ = m.client.Close()
		m.client = nil
	}
	return nil
}

func (m *linuxManager) ensureClient() error {
	if m.client != nil {
		return nil
	}
	client, err := wgctrl.New()
	if err != nil {
		return fmt.Errorf("create wgctrl client: %w", err)
	}
	m.client = client
	return nil
}
func (m *linuxManager) Stats() (*Stats, error) {
	dev, err := m.client.Device(m.ifaceName)
	if err != nil {
		return nil, fmt.Errorf("get device stats: %w", err)
	}
	s := &Stats{}
	if len(dev.Peers) > 0 {
		peer := dev.Peers[0]
		s.LastHandshake = peer.LastHandshakeTime
		s.RxBytes = peer.ReceiveBytes
		s.TxBytes = peer.TransmitBytes
		if !peer.LastHandshakeTime.IsZero() &&
			time.Since(peer.LastHandshakeTime) < 3*time.Minute {
			s.Active = true
		}
	}
	return s, nil
}

func (m *linuxManager) IsAlive() bool {
	s, err := m.Stats()
	if err != nil {
		return false
	}
	return s.Active
}
