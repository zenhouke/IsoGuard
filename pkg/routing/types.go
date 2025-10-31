package routing

import (
	"context"
	"fmt"
	"net"
	"time"
)

// RouteManager 路由管理器接口
type RouteManager interface {
	// 路由操作
	AddRoute(ctx context.Context, route *RouteConfig) error
	DeleteRoute(ctx context.Context, route *RouteConfig) error
	GetRoute(ctx context.Context, destination string) (*RouteInfo, error)
	ListRoutes(ctx context.Context, table int) ([]*RouteInfo, error)
	ListAllRoutes(ctx context.Context) ([]*RouteInfo, error)

	// 路由表操作
	FlushTable(ctx context.Context, table int) error
	ListTables(ctx context.Context) ([]int, error)

	// 默认路由操作
	SetDefaultRoute(ctx context.Context, gateway string, table int) error
	GetDefaultRoute(ctx context.Context, table int) (*RouteInfo, error)
	DeleteDefaultRoute(ctx context.Context, table int) error

	// 路由规则操作
	AddRule(ctx context.Context, rule *RuleConfig) error
	DeleteRule(ctx context.Context, rule *RuleConfig) error
	ListRules(ctx context.Context) ([]*RuleInfo, error)

	// 生命周期管理
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Shutdown(ctx context.Context) error

	// 获取子管理器
	GetForwardManager() ForwardManager
	GetNamespaceManager() NamespaceRouteManager
}

// ForwardManager 转发管理器接口
type ForwardManager interface {
	// IP转发控制
	EnableIPv4Forward() error
	// DisableIPv4Forward() error
	IsIPv4ForwardEnabled() (bool, error)

	EnableIPv6Forward() error
	// DisableIPv6Forward() error
	IsIPv6ForwardEnabled() (bool, error)

	// 接口间转发控制
	EnableForwardBetweenInterfaces(from, to string) error
	DisableForwardBetweenInterfaces(from, to string) error

	// NAT/Masquerade操作
	EnableMasquerade(outInterface string) error
	DisableMasquerade(outInterface string) error
	EnableNAT(sourceNet, outInterface string) error
	DisableNAT(sourceNet, outInterface string) error

	// 端口转发
	AddPortForward(config *PortForwardConfig) error
	DeletePortForward(config *PortForwardConfig) error
	ListPortForwards() ([]*PortForwardConfig, error)
}

// NamespaceRouteManager 网络命名空间路由管理器接口
type NamespaceRouteManager interface {
	// 命名空间路由操作
	AddRouteInNamespace(ctx context.Context, namespace string, route *RouteConfig) error
	DeleteRouteInNamespace(ctx context.Context, namespace string, route *RouteConfig) error
	ListRoutesInNamespace(ctx context.Context, namespace string, table int) ([]*RouteInfo, error)

	// 命名空间默认路由操作
	SetDefaultRouteInNamespace(ctx context.Context, namespace, gateway string, table int) error
	GetDefaultRouteInNamespace(ctx context.Context, namespace string, table int) (*RouteInfo, error)

	// 命名空间路由规则操作
	AddRuleInNamespace(ctx context.Context, namespace string, rule *RuleConfig) error
	DeleteRuleInNamespace(ctx context.Context, namespace string, rule *RuleConfig) error
	ListRulesInNamespace(ctx context.Context, namespace string) ([]*RuleInfo, error)

	// 命名空间间路由
	CreateNamespaceRoute(ctx context.Context, fromNS, toNS string, config *NamespaceRouteConfig) error
	DeleteNamespaceRoute(ctx context.Context, fromNS, toNS string, config *NamespaceRouteConfig) error
	ListNamespaceRoutes(ctx context.Context) ([]*NamespaceRouteInfo, error)
}

// RouteConfig 路由配置
type RouteConfig struct {
	// 目标网络
	Destination *net.IPNet `json:"destination"`

	// 网关地址
	Gateway net.IP `json:"gateway,omitempty"`

	// 出口接口
	Interface string `json:"interface,omitempty"`

	// 路由表ID
	Table int `json:"table,omitempty"`

	// 路由优先级/度量值
	Priority int `json:"priority,omitempty"`
	Metric   int `json:"metric,omitempty"`

	// 路由类型
	Type RouteType `json:"type,omitempty"`

	// 路由协议
	Protocol RouteProtocol `json:"protocol,omitempty"`

	// 路由范围
	Scope RouteScope `json:"scope,omitempty"`

	// 源地址（策略路由）
	Source *net.IPNet `json:"source,omitempty"`

	// 元数据
	Comment   string    `json:"comment,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// RouteInfo 路由信息
type RouteInfo struct {
	*RouteConfig

	// 运行时状态
	State    RouteState `json:"state"`
	Flags    RouteFlags `json:"flags"`
	UseCount int        `json:"use_count,omitempty"`

	// 网络接口索引
	InterfaceIndex int `json:"interface_index,omitempty"`

	// 最后更新时间
	LastUsed    *time.Time `json:"last_used,omitempty"`
	LastUpdated time.Time  `json:"last_updated"`
}

// RuleConfig 路由规则配置
type RuleConfig struct {
	// 优先级
	Priority int `json:"priority"`

	// 源地址匹配
	Source *net.IPNet `json:"source,omitempty"`

	// 目标地址匹配
	Destination *net.IPNet `json:"destination,omitempty"`

	// 输入接口匹配
	InInterface string `json:"in_interface,omitempty"`

	// 输出接口匹配
	OutInterface string `json:"out_interface,omitempty"`

	// TOS字段匹配
	TOS int `json:"tos,omitempty"`

	// fwmark匹配
	FwMark int `json:"fwmark,omitempty"`
	FwMask int `json:"fwmask,omitempty"`

	// 目标路由表
	Table int `json:"table,omitempty"`

	// 动作类型
	Action RuleAction `json:"action"`

	// 流量类型
	Flow int `json:"flow,omitempty"`

	// 元数据
	Comment   string    `json:"comment,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// RuleInfo 路由规则信息
type RuleInfo struct {
	*RuleConfig

	// 运行时状态
	State       RuleState `json:"state"`
	LastUpdated time.Time `json:"last_updated"`
}

// PortForwardConfig 端口转发配置
type PortForwardConfig struct {
	// 协议类型
	Protocol string `json:"protocol"` // tcp, udp

	// 源端口
	SourcePort int `json:"source_port"`

	// 目标地址和端口
	TargetAddress string `json:"target_address"`
	TargetPort    int    `json:"target_port"`

	// 绑定接口（可选）
	Interface string `json:"interface,omitempty"`

	// 源地址限制（可选）
	SourceAddresses []string `json:"source_addresses,omitempty"`

	// 元数据
	Comment   string    `json:"comment,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NamespaceRouteConfig 命名空间路由配置
type NamespaceRouteConfig struct {
	// 源网络（在源命名空间中）
	SourceNetwork *net.IPNet `json:"source_network"`

	// 目标网络（在目标命名空间中）
	TargetNetwork *net.IPNet `json:"target_network"`

	// Veth对名称
	VethPair VethPairConfig `json:"veth_pair"`

	// 路由配置
	Routes []RouteConfig `json:"routes"`

	// 元数据
	Comment   string    `json:"comment,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// VethPairConfig Veth对配置
type VethPairConfig struct {
	Name1 string `json:"name1"` // 第一个veth接口名
	Name2 string `json:"name2"` // 第二个veth接口名

	// IP配置
	IP1 string `json:"ip1,omitempty"` // 第一个接口IP
	IP2 string `json:"ip2,omitempty"` // 第二个接口IP
}

// NamespaceRouteInfo 命名空间路由信息
type NamespaceRouteInfo struct {
	*NamespaceRouteConfig

	FromNamespace string     `json:"from_namespace"`
	ToNamespace   string     `json:"to_namespace"`
	State         RouteState `json:"state"`
	LastUpdated   time.Time  `json:"last_updated"`
}

// RouteType 路由类型枚举
type RouteType int

const (
	RouteTypeUnicast     RouteType = iota // 单播路由
	RouteTypeLocal                        // 本地路由
	RouteTypeBroadcast                    // 广播路由
	RouteTypeMulticast                    // 多播路由
	RouteTypeBlackhole                    // 黑洞路由
	RouteTypeUnreachable                  // 不可达路由
	RouteTypeProhibit                     // 禁止路由
	RouteTypeThrow                        // 抛出路由
)

// RouteProtocol 路由协议枚举
type RouteProtocol int

const (
	RouteProtocolUnspec   RouteProtocol = iota // 未指定
	RouteProtocolRedirect                      // 重定向
	RouteProtocolKernel                        // 内核
	RouteProtocolBoot                          // 启动时
	RouteProtocolStatic                        // 静态
	RouteProtocolRA                            // 路由通告
	RouteProtocolMRT                           // MRT
	RouteProtocolZebra                         // Zebra
	RouteProtocolBird                          // BIRD
	RouteProtocolDNrouted                      // DECnet路由守护进程
	RouteProtocolXorp                          // XORP
	RouteProtocolNTK                           // Netsukuku
	RouteProtocolDHCP                          // DHCP
	RouteProtocolMrouted                       // Multicast守护进程
	RouteProtocolBabel                         // Babel
)

// RouteScope 路由范围枚举
type RouteScope int

const (
	RouteScopeUniverse RouteScope = iota // 全局路由
	RouteScopeSite                       // 站点路由
	RouteScopeLink                       // 链路路由
	RouteScopeHost                       // 主机路由
	RouteScopeNowhere                    // 无处路由
)

// RouteState 路由状态枚举
type RouteState string

const (
	RouteStateActive   RouteState = "active"
	RouteStateInactive RouteState = "inactive"
	RouteStateError    RouteState = "error"
	RouteStatePending  RouteState = "pending"
)

// RouteFlags 路由标志
type RouteFlags int

const (
	RouteFlagUp RouteFlags = 1 << iota
	RouteFlagGateway
	RouteFlagHost
	RouteFlagReinstate
	RouteFlagDynamic
	RouteFlagModified
	RouteFlagMTUDiscovery
	RouteFlagWindow
	RouteFlagIRTT
	RouteFlagReject
)

// RuleAction 路由规则动作枚举
type RuleAction int

const (
	RuleActionToTable     RuleAction = iota // 转到指定表
	RuleActionGoto                          // 跳转到指定优先级
	RuleActionNop                           // 无操作
	RuleActionUnreachable                   // 返回不可达
	RuleActionProhibit                      // 返回禁止
	RuleActionBlackhole                     // 丢弃包
)

// RuleState 路由规则状态枚举
type RuleState string

const (
	RuleStateActive   RuleState = "active"
	RuleStateInactive RuleState = "inactive"
	RuleStateError    RuleState = "error"
)

// ManagerOptions 路由管理器选项
type ManagerOptions struct {
	// 基本配置
	DefaultTable      int  `json:"default_table,omitempty"`
	EnableIPv4Forward bool `json:"enable_ipv4_forward,omitempty"`
	EnableIPv6Forward bool `json:"enable_ipv6_forward,omitempty"`

	// 性能配置
	MaxRoutes       int `json:"max_routes,omitempty"`
	MaxRules        int `json:"max_rules,omitempty"`
	MaxPortForwards int `json:"max_port_forwards,omitempty"`

	// 监控配置
	MetricsEnabled  bool          `json:"metrics_enabled,omitempty"`
	MetricsInterval time.Duration `json:"metrics_interval,omitempty"`

	// 事件配置
	EventsEnabled   bool `json:"events_enabled,omitempty"`
	EventBufferSize int  `json:"event_buffer_size,omitempty"`

	// 持久化配置
	ConfigDir string `json:"config_dir,omitempty"`

	// 日志配置
	LogLevel string `json:"log_level,omitempty"`
	LogFile  string `json:"log_file,omitempty"`
}

// Event 路由事件
type Event struct {
	Type      EventType   `json:"type"`
	Route     *RouteInfo  `json:"route,omitempty"`
	Rule      *RuleInfo   `json:"rule,omitempty"`
	Message   string      `json:"message"`
	Timestamp time.Time   `json:"timestamp"`
	Data      interface{} `json:"data,omitempty"`
}

// EventType 事件类型枚举
type EventType string

const (
	EventRouteAdded      EventType = "route_added"
	EventRouteDeleted    EventType = "route_deleted"
	EventRouteUpdated    EventType = "route_updated"
	EventRuleAdded       EventType = "rule_added"
	EventRuleDeleted     EventType = "rule_deleted"
	EventRuleUpdated     EventType = "rule_updated"
	EventForwardEnabled  EventType = "forward_enabled"
	EventForwardDisabled EventType = "forward_disabled"
	EventNATEnabled      EventType = "nat_enabled"
	EventNATDisabled     EventType = "nat_disabled"
	EventError           EventType = "error"
)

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
	ErrRouteNotFound      ErrorCode = "ROUTE_NOT_FOUND"
	ErrRouteExists        ErrorCode = "ROUTE_EXISTS"
	ErrRuleNotFound       ErrorCode = "RULE_NOT_FOUND"
	ErrRuleExists         ErrorCode = "RULE_EXISTS"
	ErrInvalidDestination ErrorCode = "INVALID_DESTINATION"
	ErrInvalidGateway     ErrorCode = "INVALID_GATEWAY"
	ErrInvalidInterface   ErrorCode = "INVALID_INTERFACE"
	ErrPermissionDenied   ErrorCode = "PERMISSION_DENIED"
	ErrSystemError        ErrorCode = "SYSTEM_ERROR"
	ErrNetworkError       ErrorCode = "NETWORK_ERROR"
)

// 常量定义
const (
	DefaultTable           = 254 // main表
	LocalTable             = 255 // local表
	DefaultMetricsInterval = 30 * time.Second
	DefaultEventBufferSize = 1000
	MaxTableID             = 2147483647
)

// 辅助函数

// ParseDestination 解析目标地址
func ParseDestination(dest string) (*net.IPNet, error) {
	if dest == "default" || dest == "0.0.0.0/0" || dest == "::/0" {
		return nil, nil // 默认路由
	}

	_, ipNet, err := net.ParseCIDR(dest)
	if err != nil {
		// 尝试解析为单个IP地址
		ip := net.ParseIP(dest)
		if ip == nil {
			return nil, fmt.Errorf("invalid destination: %s", dest)
		}
		// 为单个IP设置完整掩码
		if ip.To4() != nil {
			ipNet = &net.IPNet{IP: ip, Mask: net.CIDRMask(32, 32)}
		} else {
			ipNet = &net.IPNet{IP: ip, Mask: net.CIDRMask(128, 128)}
		}
	}

	return ipNet, nil
}

// FormatDestination 格式化目标地址
func FormatDestination(dest *net.IPNet) string {
	if dest == nil {
		return "default"
	}
	return dest.String()
}

// IsDefaultRoute 检查是否为默认路由
func IsDefaultRoute(dest *net.IPNet) bool {
	if dest == nil {
		return true
	}

	ones, bits := dest.Mask.Size()
	return ones == 0 && (bits == 32 || bits == 128)
}

// RouteTypeToNetlink 转换路由类型到netlink类型
func RouteTypeToNetlink(rt RouteType) int {
	switch rt {
	case RouteTypeUnicast:
		return 1 // RTN_UNICAST
	case RouteTypeLocal:
		return 2 // RTN_LOCAL
	case RouteTypeBroadcast:
		return 3 // RTN_BROADCAST
	case RouteTypeMulticast:
		return 5 // RTN_MULTICAST
	case RouteTypeBlackhole:
		return 6 // RTN_BLACKHOLE
	case RouteTypeUnreachable:
		return 7 // RTN_UNREACHABLE
	case RouteTypeProhibit:
		return 8 // RTN_PROHIBIT
	case RouteTypeThrow:
		return 9 // RTN_THROW
	default:
		return 1 // RTN_UNICAST
	}
}

// NetlinkToRouteType 转换netlink类型到路由类型
func NetlinkToRouteType(rt int) RouteType {
	switch rt {
	case 1:
		return RouteTypeUnicast
	case 2:
		return RouteTypeLocal
	case 3:
		return RouteTypeBroadcast
	case 5:
		return RouteTypeMulticast
	case 6:
		return RouteTypeBlackhole
	case 7:
		return RouteTypeUnreachable
	case 8:
		return RouteTypeProhibit
	case 9:
		return RouteTypeThrow
	default:
		return RouteTypeUnicast
	}
}
