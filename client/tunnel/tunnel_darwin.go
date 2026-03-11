//go:build darwin

package tunnel

import (
	"fmt"
	"net"
	"os/exec"
	"strings"
	"time"

	"golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/ipc"
	"golang.zx2c4.com/wireguard/tun"
	"golang.zx2c4.com/wireguard/wgctrl"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

// darwinManager 使用 wireguard-go 用户态实现（utun 设备）管理 macOS 隧道。
// macOS 不支持内核 WireGuard 模块，必须使用 wireguard-go 库在用户态运行。
type darwinManager struct {
	ifaceName string
	dev       *device.Device
	uapi      net.Listener
	wgClient  *wgctrl.Client
}

// New 创建 macOS 平台的隧道管理器
func New() (Manager, error) {
	return &darwinManager{}, nil
}

// Setup 在 macOS 上建立 WireGuard 隧道（用户态 wireguard-go）：
//  1. 创建 utun TUN 设备（让系统自动分配 utunX 名称）
//  2. 启动 wireguard-go Device
//  3. 创建 UAPI socket 并通过 wgctrl 配置 WireGuard 参数
//  4. 通过 ifconfig / route 设置 IP 和路由
func (m *darwinManager) Setup(cfg *Config) error {
	// 1. 创建 TUN 设备
	// 尝试使用指定名称，失败则让系统自动分配（macOS 上为 utun0, utun1, ...）
	tunDev, err := tun.CreateTUN(cfg.InterfaceName, cfg.MTU)
	if err != nil {
		// 指定名称失败，让系统自动分配
		tunDev, err = tun.CreateTUN("utun", cfg.MTU)
		if err != nil {
			return fmt.Errorf("create TUN device: %w", err)
		}
	}

	// 获取实际分配的接口名（可能是 utun3 等系统分配的名称）
	tunName, err := tunDev.Name()
	if err != nil {
		return fmt.Errorf("get TUN device name: %w", err)
	}
	m.ifaceName = tunName

	// 2. 启动 wireguard-go 用户态 Device
	logger := device.NewLogger(device.LogLevelError, "[wg] ")
	wgDev := device.NewDevice(tunDev, conn.NewDefaultBind(), logger)
	m.dev = wgDev

	// 3. 打开 UAPI unix socket 文件
	uapiFile, err := ipc.UAPIOpen(tunName)
	if err != nil {
		wgDev.Close()
		return fmt.Errorf("open UAPI socket: %w", err)
	}

	// 4. 创建 UAPI net.Listener（供 wgctrl 连接）
	uapiListener, err := ipc.UAPIListen(tunName, uapiFile)
	if err != nil {
		wgDev.Close()
		return fmt.Errorf("create UAPI listener: %w", err)
	}
	m.uapi = uapiListener

	go func() {
		for {
			c, err := uapiListener.Accept()
			if err != nil {
				return
			}
			go wgDev.IpcHandle(c)
		}
	}()

	// 5. 通过 wgctrl 配置 WireGuard 参数
	client, err := wgctrl.New()
	if err != nil {
		return fmt.Errorf("create wgctrl client: %w", err)
	}
	m.wgClient = client

	if err := m.configureWG(cfg); err != nil {
		return err
	}

	// 6. 启动设备
	if err := wgDev.Up(); err != nil {
		return fmt.Errorf("bring up WireGuard device: %w", err)
	}

	// 7. 通过 ifconfig 设置 IP 地址
	ip, ipNet, err := net.ParseCIDR(cfg.VirtualIP)
	if err != nil {
		return fmt.Errorf("parse virtual IP: %w", err)
	}
	if err := runCommand("ifconfig", m.ifaceName, "inet", ip.String(),
		ip.String(), "netmask", net.IP(ipNet.Mask).String()); err != nil {
		return fmt.Errorf("set IP address: %w", err)
	}

	// 8. 添加路由
	for _, cidr := range cfg.AllowedIPs {
		_, dst, err := net.ParseCIDR(cidr)
		if err != nil {
			continue
		}
		_ = runCommand("route", "-q", "-n", "add", "-inet",
			dst.String(), "-interface", m.ifaceName)
	}

	return nil
}

// configureWG 通过 wgctrl 配置 WireGuard 参数（密钥、Peer、Keepalive）
func (m *darwinManager) configureWG(cfg *Config) error {
	privKey, err := wgtypes.ParseKey(cfg.PrivateKey)
	if err != nil {
		return fmt.Errorf("parse private key: %w", err)
	}
	peerPubKey, err := wgtypes.ParseKey(cfg.ServerPublicKey)
	if err != nil {
		return fmt.Errorf("parse server public key: %w", err)
	}
	endpoint, err := net.ResolveUDPAddr("udp", cfg.ServerEndpoint)
	if err != nil {
		return fmt.Errorf("resolve endpoint: %w", err)
	}

	allowedIPs := make([]net.IPNet, 0, len(cfg.AllowedIPs))
	for _, cidr := range cfg.AllowedIPs {
		_, ipNet, err := net.ParseCIDR(cidr)
		if err != nil {
			continue
		}
		allowedIPs = append(allowedIPs, *ipNet)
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
	return m.wgClient.ConfigureDevice(m.ifaceName, wgCfg)
}

// Teardown 停止 wireguard-go 设备并清理路由
func (m *darwinManager) Teardown() error {
	if m.uapi != nil {
		_ = m.uapi.Close()
	}
	if m.wgClient != nil {
		m.wgClient.Close()
	}
	if m.dev != nil {
		m.dev.Down()
		m.dev.Close()
	}
	return nil
}

// Stats 查询隧道统计信息
func (m *darwinManager) Stats() (*Stats, error) {
	if m.wgClient == nil {
		return &Stats{}, nil
	}
	dev, err := m.wgClient.Device(m.ifaceName)
	if err != nil {
		return nil, err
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

// IsAlive 检查隧道是否活跃
func (m *darwinManager) IsAlive() bool {
	s, err := m.Stats()
	if err != nil {
		return false
	}
	return s.Active
}

// runCommand 执行系统命令（ifconfig、route 等）
func runCommand(name string, args ...string) error {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s: %w\n%s", name, strings.Join(args, " "), err, out)
	}
	return nil
}
