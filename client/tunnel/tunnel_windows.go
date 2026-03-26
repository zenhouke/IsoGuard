package tunnel

import (
	"encoding/hex"
	"fmt"
	"net"
	"os/exec"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

type windowsManager struct {
	ifaceName string
	wgDev     *device.Device
}

func New() (Manager, error) {
	if err := checkAdminPrivilege(); err != nil {
		return nil, err
	}
	return &windowsManager{}, nil
}

func checkAdminPrivilege() error {
	var sid *windows.SID
	err := windows.AllocateAndInitializeSid(
		&windows.SECURITY_NT_AUTHORITY,
		2,
		windows.SECURITY_BUILTIN_DOMAIN_RID,
		windows.DOMAIN_ALIAS_RID_ADMINS,
		0, 0, 0, 0, 0, 0,
		&sid)
	if err != nil {
		return nil
	}
	defer windows.FreeSid(sid)

	token := windows.GetCurrentProcessToken()
	member, err := checkTokenMembership(token, sid)
	if err != nil {
		return nil
	}
	if !member {
		return fmt.Errorf("administrator privileges required\n" +
			"  Right-click the executable and select 'Run as administrator',\n" +
			"  or run from an elevated Command Prompt / PowerShell.")
	}
	return nil
}

func checkTokenMembership(token windows.Token, sid *windows.SID) (bool, error) {
	var isMember int32
	modadvapi32 := windows.NewLazySystemDLL("advapi32.dll")
	procCheckTokenMembership := modadvapi32.NewProc("CheckTokenMembership")
	r1, _, err := procCheckTokenMembership.Call(
		uintptr(token),
		uintptr(unsafe.Pointer(sid)),
		uintptr(unsafe.Pointer(&isMember)),
	)
	if r1 == 0 {
		return false, err
	}
	return isMember != 0, nil
}

func (m *windowsManager) Setup(cfg *Config) error {
	m.ifaceName = cfg.InterfaceName

	if err := ensureWintun(); err != nil {
		return fmt.Errorf("prepare wintun driver: %w", err)
	}

	tunDev, err := tun.CreateTUN(cfg.InterfaceName, cfg.MTU)
	if err != nil {
		return fmt.Errorf("create WinTun device %q: %w", cfg.InterfaceName, err)
	}

	wgLogger := device.NewLogger(device.LogLevelError, "[wg] ")
	wgDev := device.NewDevice(tunDev, conn.NewDefaultBind(), wgLogger)
	m.wgDev = wgDev

	uapiCfg, err := buildUAPIConfig(cfg)
	if err != nil {
		return fmt.Errorf("build WireGuard config: %w", err)
	}
	if err := wgDev.IpcSetOperation(strings.NewReader(uapiCfg)); err != nil {
		wgDev.Close()
		return fmt.Errorf("configure WireGuard device: %w", err)
	}

	if err := wgDev.Up(); err != nil {
		return fmt.Errorf("bring up WireGuard device: %w", err)
	}

	ip, ipNet, err := net.ParseCIDR(cfg.VirtualIP)
	if err != nil {
		return fmt.Errorf("parse virtual IP %q: %w", cfg.VirtualIP, err)
	}
	if err := runNetsh("interface", "ip", "set", "address",
		"name="+cfg.InterfaceName, "static",
		ip.String(), net.IP(ipNet.Mask).String()); err != nil {
		return fmt.Errorf("set IP address: %w", err)
	}

	if cfg.MTU > 0 {
		if err := runNetsh("interface", "ipv4", "set", "subinterface",
			cfg.InterfaceName, fmt.Sprintf("mtu=%d", cfg.MTU),
			"store=persistent"); err != nil {
			fmt.Printf("[isoguard] Warning: failed to set MTU %d: %v\n", cfg.MTU, err)
		}
	}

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

	setInterfacePrivate(cfg.InterfaceName)

	return nil
}

func setInterfacePrivate(ifaceName string) {
	if out, err := exec.Command("powershell", "-NoProfile", "-Command",
		fmt.Sprintf(`Set-NetConnectionProfile -InterfaceAlias "%s" -NetworkCategory Private`, ifaceName),
	).CombinedOutput(); err != nil {
		fmt.Printf("[isoguard] Warning: could not set network profile to Private: %v (%s)\n",
			err, strings.TrimSpace(string(out)))
	}
}

func (m *windowsManager) Teardown() error {
	if m.wgDev != nil {
		m.wgDev.Down()
		m.wgDev.Close()
		m.wgDev = nil
	}
	return nil
}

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

func (m *windowsManager) IsAlive() bool {
	s, err := m.Stats()
	if err != nil {
		return false
	}
	return s.Active
}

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

	fmt.Fprintf(&sb, "private_key=%s\n", wgKeyToHex(privKey))
	fmt.Fprintf(&sb, "replace_peers=true\n")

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

func wgKeyToHex(key wgtypes.Key) string {
	return hex.EncodeToString(key[:])
}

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
			inPeer = true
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

func runNetsh(args ...string) error {
	out, err := exec.Command("netsh", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("netsh %s: %w\n%s", strings.Join(args, " "), err, out)
	}
	return nil
}
