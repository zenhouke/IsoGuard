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

type darwinManager struct {
	ifaceName string
	dev       *device.Device
	uapi      net.Listener
	wgClient  *wgctrl.Client
}

func New() (Manager, error) {
	return &darwinManager{}, nil
}

func (m *darwinManager) Setup(cfg *Config) error {

	tunDev, err := tun.CreateTUN(cfg.InterfaceName, cfg.MTU)
	if err != nil {

		tunDev, err = tun.CreateTUN("utun", cfg.MTU)
		if err != nil {
			return fmt.Errorf("create TUN device: %w", err)
		}
	}

	tunName, err := tunDev.Name()
	if err != nil {
		return fmt.Errorf("get TUN device name: %w", err)
	}
	m.ifaceName = tunName

	logger := device.NewLogger(device.LogLevelError, "[wg] ")
	wgDev := device.NewDevice(tunDev, conn.NewDefaultBind(), logger)
	m.dev = wgDev

	uapiFile, err := ipc.UAPIOpen(tunName)
	if err != nil {
		wgDev.Close()
		return fmt.Errorf("open UAPI socket: %w", err)
	}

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

	client, err := wgctrl.New()
	if err != nil {
		return fmt.Errorf("create wgctrl client: %w", err)
	}
	m.wgClient = client
	if err := m.configureWG(cfg); err != nil {
		return err
	}

	if err := wgDev.Up(); err != nil {
		return fmt.Errorf("bring up WireGuard device: %w", err)
	}

	ip, ipNet, err := net.ParseCIDR(cfg.VirtualIP)
	if err != nil {
		return fmt.Errorf("parse virtual IP: %w", err)
	}
	if err := runCommand("ifconfig", m.ifaceName, "inet", ip.String(),
		ip.String(), "netmask", net.IP(ipNet.Mask).String()); err != nil {
		return fmt.Errorf("set IP address: %w", err)
	}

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

func (m *darwinManager) IsAlive() bool {
	s, err := m.Stats()
	if err != nil {
		return false
	}
	return s.Active
}

func runCommand(name string, args ...string) error {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s: %w\n%s", name, strings.Join(args, " "), err, out)
	}
	return nil
}
