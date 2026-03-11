// Package tunnel 提供跨平台的 WireGuard 隧道管理接口。
//
// 平台实现：
//   - Linux:   使用内核 WireGuard 模块（通过 wgctrl + netlink）性能最优
//   - macOS:   使用 wireguard-go 用户态实现（通过 utun 设备）
//   - Windows: 使用 wireguard-go + WinTun 驱动
package tunnel

import "time"

// Config 建立 WireGuard 隧道所需的全部参数（由服务端下发）
type Config struct {
	// 本机 WireGuard 私钥（base64）
	PrivateKey string
	// 服务端 WireGuard 公钥（base64）
	ServerPublicKey string
	// 服务端 WireGuard 数据面端点，格式: "host:port"（UDP）
	ServerEndpoint string
	// 分配给本机的虚拟 IP（CIDR 格式，如 "10.10.1.2/24"）
	VirtualIP string
	// 需要通过隧道路由的网段列表（如 ["10.10.1.0/24"]）
	AllowedIPs []string
	// WireGuard 接口名称（如 "wg-isoguard"）
	InterfaceName string
	// MTU 大小
	MTU int
	// PersistentKeepalive 秒数（0 表示禁用）
	Keepalive int
}

// Stats 隧道实时统计信息
type Stats struct {
	// 最后一次 WireGuard 握手时间（零值表示尚未握手）
	LastHandshake time.Time
	// 接收字节数
	RxBytes int64
	// 发送字节数
	TxBytes int64
	// 隧道是否处于活跃状态（握手时间在 3 分钟内视为活跃）
	Active bool
}

// Manager 跨平台 WireGuard 隧道管理接口
type Manager interface {
	// Setup 根据服务端下发的配置建立 WireGuard 隧道。
	// 若隧道已存在则更新配置（幂等）。
	// 需要 root / 管理员权限。
	Setup(cfg *Config) error

	// Teardown 拆除 WireGuard 隧道并清理路由。
	// 程序退出时调用。
	Teardown() error

	// Stats 返回当前隧道的统计信息。
	Stats() (*Stats, error)

	// IsAlive 检查隧道是否处于活跃连接状态。
	// 判断依据：最后握手时间 < 3 分钟。
	IsAlive() bool
}
