//go:build linux

package tunnel

import (
	"fmt"
	"net"
	"time"

	"github.com/vishvananda/netlink"
	"golang.zx2c4.com/wireguard/wgctrl"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

// linuxManager 使用 Linux 内核 WireGuard 模块实现隧道管理。
// 通过 wgctrl（netlink）直接操作内核 WireGuard，无需用户态守护进程，性能最优。
type linuxManager struct {
	ifaceName string
	client    *wgctrl.Client
}

// New 创建 Linux 平台的隧道管理器
func New() (Manager, error) {
	client, err := wgctrl.New()
	if err != nil {
		return nil, fmt.Errorf("create wgctrl client: %w (ensure WireGuard kernel module is loaded)", err)
	}
	return &linuxManager{client: client}, nil
}

// Setup 在 Linux 上建立 WireGuard 隧道：
//  1. 创建 wireguard 类型的网络接口（若已存在则跳过）
//  2. 通过 wgctrl 配置私钥、Peer、AllowedIPs、Keepalive
//  3. 为接口分配虚拟 IP
//  4. 启用接口并添加路由
func (m *linuxManager) Setup(cfg *Config) error {
	m.ifaceName = cfg.InterfaceName

	// 1. 检查接口是否存在，不存在则创建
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

	// 2. 解析密钥
	privKey, err := wgtypes.ParseKey(cfg.PrivateKey)
	if err != nil {
		return fmt.Errorf("parse private key: %w", err)
	}
	peerPubKey, err := wgtypes.ParseKey(cfg.ServerPublicKey)
	if err != nil {
		return fmt.Errorf("parse server public key: %w", err)
	}

	// 3. 解析 AllowedIPs
	allowedIPs := make([]net.IPNet, 0, len(cfg.AllowedIPs))
	for _, cidr := range cfg.AllowedIPs {
		_, ipNet, err := net.ParseCIDR(cidr)
		if err != nil {
			return fmt.Errorf("parse allowed IP %q: %w", cidr, err)
		}
		allowedIPs = append(allowedIPs, *ipNet)
	}

	// 4. 解析服务端 UDP 端点
	endpoint, err := net.ResolveUDPAddr("udp", cfg.ServerEndpoint)
	if err != nil {
		return fmt.Errorf("resolve server endpoint %q: %w", cfg.ServerEndpoint, err)
	}

	keepalive := time.Duration(cfg.Keepalive) * time.Second

	// 5. 通过 wgctrl 配置 WireGuard 接口（覆盖写入，幂等）
	wgCfg := wgtypes.Config{
		PrivateKey:   &privKey,
		ReplacePeers: true, // 替换全部 Peer（保证配置干净）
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

	// 6. 分配虚拟 IP 地址
	addr, err := netlink.ParseAddr(cfg.VirtualIP)
	if err != nil {
		return fmt.Errorf("parse virtual IP %q: %w", cfg.VirtualIP, err)
	}
	// 先删除该接口上所有旧地址，再添加新地址
	if addrs, _ := netlink.AddrList(link, netlink.FAMILY_ALL); len(addrs) > 0 {
		for _, a := range addrs {
			_ = netlink.AddrDel(link, &a)
		}
	}
	if err := netlink.AddrAdd(link, addr); err != nil {
		return fmt.Errorf("assign virtual IP %s: %w", cfg.VirtualIP, err)
	}

	// 7. 启用接口
	if err := netlink.LinkSetUp(link); err != nil {
		return fmt.Errorf("bring up interface %s: %w", cfg.InterfaceName, err)
	}

	// 8. 添加 AllowedIPs 路由（通过 wg 接口）
	for _, cidr := range cfg.AllowedIPs {
		_, dst, err := net.ParseCIDR(cidr)
		if err != nil {
			continue
		}
		route := &netlink.Route{
			LinkIndex: link.Attrs().Index,
			Dst:       dst,
		}
		// 路由可能已存在，忽略错误
		_ = netlink.RouteAdd(route)
	}

	return nil
}

// Teardown 拆除 WireGuard 接口（同时清理路由）
func (m *linuxManager) Teardown() error {
	if m.ifaceName == "" {
		return nil
	}
	link, err := netlink.LinkByName(m.ifaceName)
	if err != nil {
		return nil // 接口不存在，无需清理
	}
	if err := netlink.LinkDel(link); err != nil {
		return fmt.Errorf("delete interface %s: %w", m.ifaceName, err)
	}
	m.client.Close()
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

// IsAlive 检查隧道是否正常工作
func (m *linuxManager) IsAlive() bool {
	s, err := m.Stats()
	if err != nil {
		return false
	}
	return s.Active
}
