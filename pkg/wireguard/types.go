package wireguard

import (
	"context"
	"net"
	"time"

	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

// Manager WireGuard管理器接口
type Manager interface {
	// 设备管理
	CreateDevice(ctx context.Context, config *DeviceConfig) (*Device, error)
	DeleteDevice(ctx context.Context, name string) error
	GetDevice(ctx context.Context, name string) (*Device, error)
	ListDevices(ctx context.Context) ([]*Device, error)

	// 配置管理
	ConfigureDevice(ctx context.Context, name string, config *DeviceConfig) error
	UpdateDevice(ctx context.Context, name string, config *DeviceConfig) error

	// Peer管理
	AddPeer(ctx context.Context, deviceName string, peer *PeerConfig) error
	RemovePeer(ctx context.Context, deviceName string, publicKey string) error
	UpdatePeer(ctx context.Context, deviceName string, peer *PeerConfig) error
	ListPeers(ctx context.Context, deviceName string) ([]*PeerConfig, error)

	// 状态监控
	GetDeviceStatus(ctx context.Context, name string) (*DeviceStatus, error)
	GetPeerStatus(ctx context.Context, deviceName, publicKey string) (*PeerStatus, error)

	// 生命周期管理
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Shutdown(ctx context.Context) error

	// 获取子管理器
	GetNamespaceManager() NamespaceManager
}

// KeyManager 密钥管理器接口
type KeyManager interface {
	// 密钥对生成
	GenerateKeyPair() (*KeyPair, error)
	GeneratePrivateKey() (*PrivateKey, error)
	DerivePublicKey(privateKey *PrivateKey) (*PublicKey, error)

	// 密钥验证
	ValidatePrivateKey(key string) error
	ValidatePublicKey(key string) error

	// 密钥转换
	ParsePrivateKey(key string) (*PrivateKey, error)
	ParsePublicKey(key string) (*PublicKey, error)

	// 密钥存储（可选，用于持久化）
	StoreKeyPair(name string, keyPair *KeyPair) error
	LoadKeyPair(name string) (*KeyPair, error)
	DeleteKeyPair(name string) error
}

// ConfigManager 配置管理器接口
type ConfigManager interface {
	// 配置文件操作
	GenerateConfig(config *DeviceConfig) (string, error)
	ParseConfig(configData string) (*DeviceConfig, error)
	ValidateConfig(config *DeviceConfig) error
	ValidatePeer(peer *PeerConfig) error

	AddPeerToConfig(config *DeviceConfig, peer *PeerConfig) error
	RemovePeerFromConfig(config *DeviceConfig, publicKey string) error
	UpdatePeerInConfig(config *DeviceConfig, peer *PeerConfig) error
	SetServerPublicKey(config *DeviceConfig, serverPublicKey string) error

	// 配置模板
	CreateServerConfig(network string, port int) (*DeviceConfig, error)
	CreateClientConfig(serverEndpoint string, allowedIPs []string) (*DeviceConfig, error)
	CreateClientConfigForTesting(serverEndpoint string, allowedIPs []string) (*DeviceConfig, error)

	// 配置持久化
	SaveConfig(name string, config *DeviceConfig) error
	LoadConfig(name string) (*DeviceConfig, error)
	DeleteConfig(name string) error
	ListConfigs() ([]string, error)
}

// Device WireGuard设备
type Device struct {
	Name      string        `json:"name"`
	Namespace string        `json:"namespace,omitempty"`
	Config    *DeviceConfig `json:"config"`
	Status    DeviceStatus  `json:"status"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`

	// 内部字段
	device    *device.Device `json:"-"`
	tunDevice tun.Device     `json:"-"`
	uapi      net.Listener   `json:"-"`
}

// DeviceConfig WireGuard设备配置
type DeviceConfig struct {
	// 基本配置
	Name       string `json:"name,omitempty"`
	PrivateKey string `json:"private_key" validate:"required"`
	PublicKey  string `json:"public_key,omitempty"`

	// 网络配置
	ListenPort int      `json:"listen_port,omitempty" validate:"min=0,max=65535"`
	Address    []string `json:"address,omitempty"`
	DNS        []string `json:"dns,omitempty"`
	MTU        int      `json:"mtu,omitempty" validate:"min=68,max=65535"`

	// 高级配置
	Table      int    `json:"table,omitempty"`
	PreUp      string `json:"pre_up,omitempty"`
	PostUp     string `json:"post_up,omitempty"`
	PreDown    string `json:"pre_down,omitempty"`
	PostDown   string `json:"post_down,omitempty"`
	SaveConfig bool   `json:"save_config,omitempty"`

	// Peer配置
	Peers []*PeerConfig `json:"peers,omitempty"`

	// 命名空间相关
	Namespace string `json:"namespace,omitempty"`
}

// PeerConfig Peer配置
type PeerConfig struct {
	// 基本信息
	PublicKey    string   `json:"public_key" validate:"required"`
	PresharedKey string   `json:"preshared_key,omitempty"`
	AllowedIPs   []string `json:"allowed_ips,omitempty"`

	// 连接配置
	Endpoint            string `json:"endpoint,omitempty"`
	PersistentKeepalive int    `json:"persistent_keepalive,omitempty" validate:"min=0,max=65535"`

	// 元数据
	Comment   string    `json:"comment,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// 状态信息（运行时）
	LastHandshake *time.Time `json:"last_handshake,omitempty"`
	RxBytes       int64      `json:"rx_bytes,omitempty"`
	TxBytes       int64      `json:"tx_bytes,omitempty"`
}

// KeyPair 密钥对
type KeyPair struct {
	PrivateKey *PrivateKey `json:"private_key"`
	PublicKey  *PublicKey  `json:"public_key"`
	CreatedAt  time.Time   `json:"created_at"`
}

// PrivateKey 私钥
type PrivateKey struct {
	Key       wgtypes.Key `json:"-"`
	KeyString string      `json:"key"`
}

// PublicKey 公钥
type PublicKey struct {
	Key       wgtypes.Key `json:"-"`
	KeyString string      `json:"key"`
}

// DeviceStatus 设备状态
type DeviceStatus struct {
	Name         string                 `json:"name"`
	Type         string                 `json:"type"`
	State        DeviceState            `json:"state"`
	ListenPort   int                    `json:"listen_port"`
	FirewallMark int                    `json:"firewall_mark"`
	PublicKey    string                 `json:"public_key"`
	Peers        map[string]*PeerStatus `json:"peers"`

	// 统计信息
	RxBytes     int64     `json:"rx_bytes"`
	TxBytes     int64     `json:"tx_bytes"`
	PeerCount   int       `json:"peer_count"`
	LastUpdated time.Time `json:"last_updated"`
}

// PeerStatus Peer状态
type PeerStatus struct {
	PublicKey           string     `json:"public_key"`
	PresharedKey        string     `json:"preshared_key,omitempty"`
	Endpoint            string     `json:"endpoint,omitempty"`
	AllowedIPs          []string   `json:"allowed_ips"`
	LastHandshake       *time.Time `json:"last_handshake,omitempty"`
	RxBytes             int64      `json:"rx_bytes"`
	TxBytes             int64      `json:"tx_bytes"`
	PersistentKeepalive int        `json:"persistent_keepalive"`
	ProtocolVersion     int        `json:"protocol_version"`

	// 连接状态
	Connected          bool          `json:"connected"`
	LastSeen           *time.Time    `json:"last_seen,omitempty"`
	ConnectionDuration time.Duration `json:"connection_duration"`
}

// DeviceState 设备状态枚举
type DeviceState string

const (
	DeviceStateInactive DeviceState = "inactive"
	DeviceStateActive   DeviceState = "active"
	DeviceStateError    DeviceState = "error"
	DeviceStateStopping DeviceState = "stopping"
	DeviceStateStarting DeviceState = "starting"
)

// PeerState Peer状态枚举
type PeerState string

const (
	PeerStateDisconnected PeerState = "disconnected"
	PeerStateConnected    PeerState = "connected"
	PeerStateStale        PeerState = "stale"
)

// Event 事件类型
type Event struct {
	Type      EventType   `json:"type"`
	Device    string      `json:"device,omitempty"`
	Peer      string      `json:"peer,omitempty"`
	Message   string      `json:"message"`
	Timestamp time.Time   `json:"timestamp"`
	Data      interface{} `json:"data,omitempty"`
}

// EventType 事件类型枚举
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

// ManagerOptions 管理器选项
type ManagerOptions struct {
	// 基本配置
	DefaultNamespace string `json:"default_namespace,omitempty"`
	DefaultMTU       int    `json:"default_mtu,omitempty"`

	// 性能配置
	MaxDevices        int `json:"max_devices,omitempty"`
	MaxPeersPerDevice int `json:"max_peers_per_device,omitempty"`

	// 监控配置
	MetricsEnabled  bool          `json:"metrics_enabled,omitempty"`
	MetricsInterval time.Duration `json:"metrics_interval,omitempty"`

	// 事件配置
	EventsEnabled   bool `json:"events_enabled,omitempty"`
	EventBufferSize int  `json:"event_buffer_size,omitempty"`

	// 持久化配置
	ConfigDir string `json:"config_dir,omitempty"`
	KeyDir    string `json:"key_dir,omitempty"`

	// 日志配置
	LogLevel string `json:"log_level,omitempty"`
	LogFile  string `json:"log_file,omitempty"`
}

// 错误定义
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

// ErrorCode 错误代码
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

// 常量定义
const (
	DefaultMTU              = 1420
	DefaultKeepaliveTimeout = 25 * time.Second
	DefaultMetricsInterval  = 30 * time.Second
	DefaultEventBufferSize  = 1000
	MaxDeviceName           = 15
	MaxConfigSize           = 1024 * 1024 // 1MB
)
