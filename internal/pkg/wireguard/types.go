//go:build linux

package wireguard

import (
	"context"
	nsutil "isoguard/internal/pkg/netns"
	"net"
	"time"

	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

type Manager interface {
	CreateDevice(ctx context.Context, config *DeviceConfig) (*Device, error)
	DeleteDevice(ctx context.Context, name string) error
	GetDevice(ctx context.Context, name string) (*Device, error)
	ListDevices(ctx context.Context) ([]*Device, error)
	ConfigureDevice(ctx context.Context, name string, config *DeviceConfig) error
	UpdateDevice(ctx context.Context, name string, config *DeviceConfig) error
	AddPeer(ctx context.Context, deviceName string, peer *PeerConfig) error
	RemovePeer(ctx context.Context, deviceName string, publicKey string) error
	UpdatePeer(ctx context.Context, deviceName string, peer *PeerConfig) error
	ListPeers(ctx context.Context, deviceName string) ([]*PeerConfig, error)
	GetDeviceStatus(ctx context.Context, name string) (*DeviceStatus, error)
	GetPeerStatus(ctx context.Context, deviceName, publicKey string) (*PeerStatus, error)
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Shutdown(ctx context.Context) error
	GetNamespaceManager() nsutil.Manager
}
type KeyManager interface {
	GenerateKeyPair() (*KeyPair, error)
	GeneratePrivateKey() (*PrivateKey, error)
	DerivePublicKey(privateKey *PrivateKey) (*PublicKey, error)
	ValidatePrivateKey(key string) error
	ValidatePublicKey(key string) error
	ParsePrivateKey(key string) (*PrivateKey, error)
	ParsePublicKey(key string) (*PublicKey, error)
	StoreKeyPair(name string, keyPair *KeyPair) error
	LoadKeyPair(name string) (*KeyPair, error)
	DeleteKeyPair(name string) error
}
type ConfigManager interface {
	GenerateConfig(config *DeviceConfig) (string, error)
	ParseConfig(configData string) (*DeviceConfig, error)
	ValidateConfig(config *DeviceConfig) error
	ValidatePeer(peer *PeerConfig) error
	AddPeerToConfig(config *DeviceConfig, peer *PeerConfig) error
	RemovePeerFromConfig(config *DeviceConfig, publicKey string) error
	UpdatePeerInConfig(config *DeviceConfig, peer *PeerConfig) error
	SetServerPublicKey(config *DeviceConfig, serverPublicKey string) error
	CreateServerConfig(network string, port int) (*DeviceConfig, error)
	CreateClientConfig(serverEndpoint string, allowedIPs []string) (*DeviceConfig, error)
	CreateClientConfigForTesting(serverEndpoint string, allowedIPs []string) (*DeviceConfig, error)
	SaveConfig(name string, config *DeviceConfig) error
	LoadConfig(name string) (*DeviceConfig, error)
	DeleteConfig(name string) error
	ListConfigs() ([]string, error)
}
type Device struct {
	Name      string         `json:"name"`
	Namespace string         `json:"namespace,omitempty"`
	Config    *DeviceConfig  `json:"config"`
	Status    DeviceStatus   `json:"status"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	device    *device.Device `json:"-"`
	tunDevice tun.Device     `json:"-"`
	uapi      net.Listener   `json:"-"`
}
type DeviceConfig struct {
	Name       string        `json:"name,omitempty"`
	PrivateKey string        `json:"private_key" validate:"required"`
	PublicKey  string        `json:"public_key,omitempty"`
	ListenPort int           `json:"listen_port,omitempty" validate:"min=0,max=65535"`
	Address    []string      `json:"address,omitempty"`
	DNS        []string      `json:"dns,omitempty"`
	MTU        int           `json:"mtu,omitempty" validate:"min=68,max=65535"`
	Table      int           `json:"table,omitempty"`
	PreUp      string        `json:"pre_up,omitempty"`
	PostUp     string        `json:"post_up,omitempty"`
	PreDown    string        `json:"pre_down,omitempty"`
	PostDown   string        `json:"post_down,omitempty"`
	SaveConfig bool          `json:"save_config,omitempty"`
	Peers      []*PeerConfig `json:"peers,omitempty"`
	Namespace  string        `json:"namespace,omitempty"`
}
type PeerConfig struct {
	PublicKey           string     `json:"public_key" validate:"required"`
	PresharedKey        string     `json:"preshared_key,omitempty"`
	AllowedIPs          []string   `json:"allowed_ips,omitempty"`
	Endpoint            string     `json:"endpoint,omitempty"`
	PersistentKeepalive int        `json:"persistent_keepalive,omitempty" validate:"min=0,max=65535"`
	Comment             string     `json:"comment,omitempty"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
	LastHandshake       *time.Time `json:"last_handshake,omitempty"`
	RxBytes             int64      `json:"rx_bytes,omitempty"`
	TxBytes             int64      `json:"tx_bytes,omitempty"`
}
type KeyPair struct {
	PrivateKey *PrivateKey `json:"private_key"`
	PublicKey  *PublicKey  `json:"public_key"`
	CreatedAt  time.Time   `json:"created_at"`
}
type PrivateKey struct {
	Key       wgtypes.Key `json:"-"`
	KeyString string      `json:"key"`
}
type PublicKey struct {
	Key       wgtypes.Key `json:"-"`
	KeyString string      `json:"key"`
}
type DeviceStatus struct {
	Name         string                 `json:"name"`
	Type         string                 `json:"type"`
	State        DeviceState            `json:"state"`
	ListenPort   int                    `json:"listen_port"`
	FirewallMark int                    `json:"firewall_mark"`
	PublicKey    string                 `json:"public_key"`
	Peers        map[string]*PeerStatus `json:"peers"`
	RxBytes      int64                  `json:"rx_bytes"`
	TxBytes      int64                  `json:"tx_bytes"`
	PeerCount    int                    `json:"peer_count"`
	LastUpdated  time.Time              `json:"last_updated"`
}
type PeerStatus struct {
	PublicKey           string        `json:"public_key"`
	PresharedKey        string        `json:"preshared_key,omitempty"`
	Endpoint            string        `json:"endpoint,omitempty"`
	AllowedIPs          []string      `json:"allowed_ips"`
	LastHandshake       *time.Time    `json:"last_handshake,omitempty"`
	RxBytes             int64         `json:"rx_bytes"`
	TxBytes             int64         `json:"tx_bytes"`
	PersistentKeepalive int           `json:"persistent_keepalive"`
	ProtocolVersion     int           `json:"protocol_version"`
	Connected           bool          `json:"connected"`
	LastSeen            *time.Time    `json:"last_seen,omitempty"`
	ConnectionDuration  time.Duration `json:"connection_duration"`
}
type DeviceState string

const (
	DeviceStateInactive DeviceState = "inactive"
	DeviceStateActive   DeviceState = "active"
	DeviceStateError    DeviceState = "error"
	DeviceStateStopping DeviceState = "stopping"
	DeviceStateStarting DeviceState = "starting"
)

type PeerState string

const (
	PeerStateDisconnected PeerState = "disconnected"
	PeerStateConnected    PeerState = "connected"
	PeerStateStale        PeerState = "stale"
)

type Event struct {
	Type      EventType   `json:"type"`
	Device    string      `json:"device,omitempty"`
	Peer      string      `json:"peer,omitempty"`
	Message   string      `json:"message"`
	Timestamp time.Time   `json:"timestamp"`
	Data      interface{} `json:"data,omitempty"`
}
type EventType string

const (
	EventDeviceCreated    EventType = "device_created"
	EventDeviceDeleted    EventType = "device_deleted"
	EventDeviceStarted    EventType = "device_started"
	EventDeviceStopped    EventType = "device_stopped"
	EventDeviceError      EventType = "device_error"
	EventPeerAdded        EventType = "peer_added"
	EventPeerRemoved      EventType = "peer_removed"
	EventPeerConnected    EventType = "peer_connected"
	EventPeerDisconnected EventType = "peer_disconnected"
	EventPeerHandshake    EventType = "peer_handshake"
)

type ManagerOptions struct {
	DefaultNamespace  string        `json:"default_namespace,omitempty"`
	DefaultMTU        int           `json:"default_mtu,omitempty"`
	MaxDevices        int           `json:"max_devices,omitempty"`
	MaxPeersPerDevice int           `json:"max_peers_per_device,omitempty"`
	MetricsEnabled    bool          `json:"metrics_enabled,omitempty"`
	MetricsInterval   time.Duration `json:"metrics_interval,omitempty"`
	EventsEnabled     bool          `json:"events_enabled,omitempty"`
	EventBufferSize   int           `json:"event_buffer_size,omitempty"`
	ConfigDir         string        `json:"config_dir,omitempty"`
	KeyDir            string        `json:"key_dir,omitempty"`
	LogLevel          string        `json:"log_level,omitempty"`
	LogFile           string        `json:"log_file,omitempty"`
}
type Error struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
	Details string    `json:"details,omitempty"`
}

func (e *Error) Error() string {
	if e.Details != "" {
		return e.Message + ": " + e.Details
	}
	return e.Message
}

type ErrorCode string

const (
	ErrDeviceNotFound   ErrorCode = "DEVICE_NOT_FOUND"
	ErrDeviceExists     ErrorCode = "DEVICE_EXISTS"
	ErrPeerNotFound     ErrorCode = "PEER_NOT_FOUND"
	ErrPeerExists       ErrorCode = "PEER_EXISTS"
	ErrInvalidConfig    ErrorCode = "INVALID_CONFIG"
	ErrInvalidKey       ErrorCode = "INVALID_KEY"
	ErrPermissionDenied ErrorCode = "PERMISSION_DENIED"
	ErrNetworkError     ErrorCode = "NETWORK_ERROR"
	ErrSystemError      ErrorCode = "SYSTEM_ERROR"
)
const (
	DefaultMTU              = 1420
	DefaultKeepaliveTimeout = 25 * time.Second
	DefaultMetricsInterval  = 30 * time.Second
	DefaultEventBufferSize  = 1000
	MaxDeviceName           = 15
	MaxConfigSize           = 1024 * 1024
)
