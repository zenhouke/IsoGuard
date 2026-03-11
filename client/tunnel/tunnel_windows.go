//go:build windows

// Windows 平台 WireGuard 隧道实现。
// 由于 Windows 上 wireguard-go 不提供 UAPI socket，
// 改用 device.IpcSetOperation / IpcGetOperation 直接与设备通信。
package tunnel

import (
	"encoding/hex"
	"fmt"
	"net"
	"os/exec"
	"strings"
	"time"

	"golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

// windowsManager 使用 wireguard-go + WinTun 驱动管理 Windows 隧道。
// 配置通过 device.IpcSetOperation 直接写入（无需 UAPI socket）。
// 需要提前将 wintun.dll 放置在程序同目录（https://www.wintun.net/）。
type windowsManager struct {
	ifaceName string
	wgDev     *device.Device
}

// New 创建 Windows 平台的隧道管理器
func New() (Manager, error) {
	return &windowsManager{}, nil
}

// Setup 在 Windows 上建立 WireGuard 隧道：
//  1. 创建 WinTun 适配器
//  2. 启动 wireguard-go Device
//  3. 通过 IpcSetOperation 直接写入 WireGuard 配置（UAPI 格式）
//  4. 通过 netsh 配置 IP 地址和路由
func (m *windowsManager) Setup(cfg *Config) error {
	m.ifaceName = cfg.InterfaceName

	// 1. 创建 WinTun TUN 设备（需要 wintun.dll）
	tunDev, err := tun.CreateTUN(cfg.InterfaceName, cfg.MTU)
	if err != nil {
		return fmt.Errorf("create WinTun device %q: %w\n(ensure wintun.dll is in the same directory)", cfg.InterfaceName, err)
	}

	// 2. 启动 wireguard-go Device
	wgLogger := device.NewLogger(device.LogLevelError, "[wg] ")
	wgDev := device.NewDevice(tunDev, conn.NewDefaultBind(), wgLogger)
	m.wgDev = wgDev

	// 3. 通过 IpcSetOperation 直接配置（UAPI 协议格式，key=hex）
	uapiCfg, err := buildUAPIConfig(cfg)
	if err != nil {
		return fmt.Errorf("build WireGuard config: %w", err)
	}
	if err := wgDev.IpcSetOperation(strings.NewReader(uapiCfg)); err != nil {
		wgDev.Close()
		return fmt.Errorf("configure WireGuard device: %w", err)
	}

	// 4. 启动设备（开始监听/收发包）
	if err := wgDev.Up(); err != nil {
		return fmt.Errorf("bring up WireGuard device: %w", err)
	}

	// 5. 通过 netsh 设置虚拟 IP 地址
	ip, ipNet, err := net.ParseCIDR(cfg.VirtualIP)
	if err != nil {
		return fmt.Errorf("parse virtual IP %q: %w", cfg.VirtualIP, err)
	}
	if err := runNetsh("interface", "ip", "set", "address",
		"name="+cfg.InterfaceName, "static",
		ip.String(), net.IP(ipNet.Mask).String()); err != nil {
		return fmt.Errorf("set IP address: %w", err)
	}

	// 6. 添加路由规则
	for _, cidr := range cfg.AllowedIPs {
		_, dst, err := net.ParseCIDR(cidr)
		if err != nil {
			continue
		}
		ones, bits := dst.Mask.Size()
		if bits == 0 {
			continue
		}
		_ = runNetsh("interface", "ip", "add", "route",
			fmt.Sprintf("%s/%d", dst.IP.String(), ones),
			cfg.InterfaceName)
	}

	return nil
}

// Teardown 停止 WireGuard 设备并清理资源
func (m *windowsManager) Teardown() error {
	if m.wgDev != nil {
		m.wgDev.Down()
		m.wgDev.Close()
		m.wgDev = nil
	}
	return nil
}

// Stats 通过 IpcGetOperation 读取设备状态并解析
func (m *windowsManager) Stats() (*Stats, error) {
	if m.wgDev == nil {
		return &Stats{}, nil
	}
	var sb strings.Builder
	if err := m.wgDev.IpcGetOperation(&sb); err != nil {
		return nil, fmt.Errorf("get WireGuard stats: %w", err)
	}
	return parseUAPIStats(sb.String()), nil
}

// IsAlive 检查隧道是否活跃（最近 3 分钟内有握手）
func (m *windowsManager) IsAlive() bool {
	s, err := m.Stats()
	if err != nil {
		return false
	}
	return s.Active
}

// ── 工具函数 ──────────────────────────────────────────────────────────────────

// buildUAPIConfig 将隧道配置序列化为 WireGuard UAPI 协议格式。
// UAPI 协议使用小写十六进制编码的密钥（而非 base64）。
func buildUAPIConfig(cfg *Config) (string, error) {
	privKey, err := wgtypes.ParseKey(cfg.PrivateKey)
	if err != nil {
		return "", fmt.Errorf("parse private key: %w", err)
	}
	peerPubKey, err := wgtypes.ParseKey(cfg.ServerPublicKey)
	if err != nil {
		return "", fmt.Errorf("parse server public key: %w", err)
	}
	endpoint, err := net.ResolveUDPAddr("udp", cfg.ServerEndpoint)
	if err != nil {
		return "", fmt.Errorf("resolve endpoint %q: %w", cfg.ServerEndpoint, err)
	}

	var sb strings.Builder

	// 设备配置段
	fmt.Fprintf(&sb, "private_key=%s\n", wgKeyToHex(privKey))
	fmt.Fprintf(&sb, "replace_peers=true\n")

	// Peer 配置段
	fmt.Fprintf(&sb, "public_key=%s\n", wgKeyToHex(peerPubKey))
	fmt.Fprintf(&sb, "endpoint=%s\n", endpoint.String())
	fmt.Fprintf(&sb, "replace_allowed_ips=true\n")
	for _, cidr := range cfg.AllowedIPs {
		fmt.Fprintf(&sb, "allowed_ip=%s\n", cidr)
	}
	if cfg.Keepalive > 0 {
		fmt.Fprintf(&sb, "persistent_keepalive_interval=%d\n", cfg.Keepalive)
	}

	return sb.String(), nil
}

// wgKeyToHex 将 wgtypes.Key（32 字节）转为小写十六进制字符串（UAPI 格式）
func wgKeyToHex(key wgtypes.Key) string {
	return hex.EncodeToString(key[:])
}

// parseUAPIStats 解析 IpcGetOperation 输出的 UAPI 格式字符串，提取统计信息。
//
// UAPI 输出示例（Peer 段）:
//
//	public_key=<hex>
//	last_handshake_time_sec=1741234567
//	rx_bytes=102400
//	tx_bytes=51200
func parseUAPIStats(output string) *Stats {
	s := &Stats{}
	inPeer := false

	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key, val := parts[0], parts[1]

		if key == "public_key" {
			inPeer = true // 进入 Peer 段
		}

		if !inPeer {
			continue
		}

		switch key {
		case "last_handshake_time_sec":
			var sec int64
			fmt.Sscanf(val, "%d", &sec)
			if sec > 0 {
				s.LastHandshake = time.Unix(sec, 0)
				if time.Since(s.LastHandshake) < 3*time.Minute {
					s.Active = true
				}
			}
		case "rx_bytes":
			fmt.Sscanf(val, "%d", &s.RxBytes)
		case "tx_bytes":
			fmt.Sscanf(val, "%d", &s.TxBytes)
		}
	}

	return s
}

// runNetsh 执行 netsh 命令
func runNetsh(args ...string) error {
	out, err := exec.Command("netsh", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("netsh %s: %w\n%s", strings.Join(args, " "), err, out)
	}
	return nil
}
