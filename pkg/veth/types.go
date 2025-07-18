package veth

import (
	"time"
)

// VethStatus veth接口状态枚举
type VethStatus int

const (
	VethStatusUnknown VethStatus = iota
	VethStatusDown               // 接口关闭
	VethStatusUp                 // 接口启动
	VethStatusError              // 接口错误
)

func (s VethStatus) String() string {
	switch s {
	case VethStatusDown:
		return "DOWN"
	case VethStatusUp:
		return "UP"
	case VethStatusError:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// VethStatusInfo veth接口状态信息
type VethStatusInfo struct {
	Name      string           `json:"name"`       // 接口名
	Namespace string           `json:"namespace"`  // 命名空间
	Interface *InterfaceStatus `json:"interface"`  // 接口详细状态
	UpdatedAt time.Time        `json:"updated_at"` // 更新时间
}

// VethPairConfig veth对配置
type VethPairConfig struct {
	// 基础配置
	Name1 string `json:"name1"` // 第一个veth接口名
	Name2 string `json:"name2"` // 第二个veth接口名
	MTU   int    `json:"mtu"`   // MTU大小

	// 接口配置
	Interface1 *VethInterfaceConfig `json:"interface1,omitempty"` // 第一个接口配置
	Interface2 *VethInterfaceConfig `json:"interface2,omitempty"` // 第二个接口配置

	// 元数据
	Description string            `json:"description,omitempty"` // 描述
	Labels      map[string]string `json:"labels,omitempty"`      // 标签
	CreatedBy   string            `json:"created_by,omitempty"`  // 创建者
}

// VethInterfaceConfig veth接口配置
type VethInterfaceConfig struct {
	// IP配置
	IPAddresses []string `json:"ip_addresses,omitempty"` // IP地址列表
	Gateway     string   `json:"gateway,omitempty"`      // 网关地址

	// 接口状态
	Up bool `json:"up"` // 是否启动接口

	// 命名空间
	Namespace string `json:"namespace,omitempty"` // 目标命名空间

	// 高级配置
	MAC        string `json:"mac,omitempty"`          // MAC地址
	Master     string `json:"master,omitempty"`       // 主接口（用于bridge）
	Alias      string `json:"alias,omitempty"`        // 接口别名
	TxQueueLen int    `json:"tx_queue_len,omitempty"` // 发送队列长度
}

// VethPair veth对信息
type VethPair struct {
	// 基础信息
	ID    string `json:"id"`    // 唯一标识
	Name1 string `json:"name1"` // 第一个接口名
	Name2 string `json:"name2"` // 第二个接口名
	MTU   int    `json:"mtu"`   // MTU大小

	// 配置
	Config *VethPairConfig `json:"config"` // 原始配置

	// 状态
	Status VethStatus `json:"status"` // 当前状态

	// 接口状态
	Interface1Status *InterfaceStatus `json:"interface1_status,omitempty"`
	Interface2Status *InterfaceStatus `json:"interface2_status,omitempty"`

	// 时间戳
	CreatedAt time.Time `json:"created_at"` // 创建时间
	UpdatedAt time.Time `json:"updated_at"` // 更新时间
}

// InterfaceStatus 接口状态信息
type InterfaceStatus struct {
	Name        string          `json:"name"`                 // 接口名
	State       string          `json:"state"`                // 状态(UP/DOWN)
	MTU         int             `json:"mtu"`                  // MTU
	MAC         string          `json:"mac"`                  // MAC地址
	IPAddresses []string        `json:"ip_addresses"`         // IP地址
	Namespace   string          `json:"namespace,omitempty"`  // 命名空间
	Master      string          `json:"master,omitempty"`     // 主接口
	Index       int             `json:"index"`                // 接口索引
	Type        string          `json:"type"`                 // 接口类型
	Flags       []string        `json:"flags"`                // 接口标志
	Statistics  *InterfaceStats `json:"statistics,omitempty"` // 统计信息
	LastSeen    time.Time       `json:"last_seen"`            // 最后检查时间
}

// InterfaceStats 接口统计信息
type InterfaceStats struct {
	// 接收统计
	RxPackets uint64 `json:"rx_packets"` // 接收包数
	RxBytes   uint64 `json:"rx_bytes"`   // 接收字节数
	RxErrors  uint64 `json:"rx_errors"`  // 接收错误数
	RxDropped uint64 `json:"rx_dropped"` // 接收丢弃数

	// 发送统计
	TxPackets uint64 `json:"tx_packets"` // 发送包数
	TxBytes   uint64 `json:"tx_bytes"`   // 发送字节数
	TxErrors  uint64 `json:"tx_errors"`  // 发送错误数
	TxDropped uint64 `json:"tx_dropped"` // 发送丢弃数
}

// NamespaceVethConfig 命名空间veth对配置
type NamespaceVethConfig struct {
	// 基础配置
	PairName string `json:"pair_name"` // veth对名称前缀

	// 命名空间配置
	Namespace1 string `json:"namespace1"` // 第一个命名空间（空字符串表示主机命名空间）
	Namespace2 string `json:"namespace2"` // 第二个命名空间

	// 接口名称
	InterfaceName1 string `json:"interface_name1"` // 第一个命名空间中的接口名
	InterfaceName2 string `json:"interface_name2"` // 第二个命名空间中的接口名

	// 网络配置
	Network1 *NamespaceNetworkConfig `json:"network1,omitempty"` // 第一个命名空间网络配置
	Network2 *NamespaceNetworkConfig `json:"network2,omitempty"` // 第二个命名空间网络配置

	// 高级配置
	MTU         int               `json:"mtu,omitempty"`         // MTU大小
	Description string            `json:"description,omitempty"` // 描述
	Labels      map[string]string `json:"labels,omitempty"`      // 标签
}

// NamespaceNetworkConfig 命名空间网络配置
type NamespaceNetworkConfig struct {
	// IP配置
	IPAddress string   `json:"ip_address,omitempty"` // IP地址/掩码
	Gateway   string   `json:"gateway,omitempty"`    // 网关
	Routes    []string `json:"routes,omitempty"`     // 额外路由

	// DNS配置
	DNS []string `json:"dns,omitempty"` // DNS服务器

	// 高级配置
	EnableIPForward bool `json:"enable_ip_forward,omitempty"` // 启用IP转发
}

// NamespaceVethPair 命名空间veth对信息
type NamespaceVethPair struct {
	// 基础信息
	ID       string `json:"id"`        // 唯一标识
	PairName string `json:"pair_name"` // veth对名称

	// 命名空间信息
	Namespace1     string `json:"namespace1"`      // 第一个命名空间
	Namespace2     string `json:"namespace2"`      // 第二个命名空间
	InterfaceName1 string `json:"interface_name1"` // 第一个接口名
	InterfaceName2 string `json:"interface_name2"` // 第二个接口名

	// 配置
	Config *NamespaceVethConfig `json:"config"` // 原始配置

	// 状态
	Status       VethStatus        `json:"status"`                 // 整体状态
	Interface1   *InterfaceStatus  `json:"interface1,omitempty"`   // 第一个接口状态
	Interface2   *InterfaceStatus  `json:"interface2,omitempty"`   // 第二个接口状态
	Connectivity *ConnectivityInfo `json:"connectivity,omitempty"` // 连通性信息

	// 时间戳
	CreatedAt time.Time `json:"created_at"` // 创建时间
	UpdatedAt time.Time `json:"updated_at"` // 更新时间
}

// ConnectivityInfo 连通性信息
type ConnectivityInfo struct {
	Connected    bool      `json:"connected"`    // 是否连通
	LastPingTime time.Time `json:"last_ping"`    // 最后ping时间
	RTT          int64     `json:"rtt_ms"`       // 往返时间(毫秒)
	PacketLoss   float64   `json:"packet_loss"`  // 丢包率
	LastChecked  time.Time `json:"last_checked"` // 最后检查时间
}

// VethFilter veth过滤器
type VethFilter struct {
	// 基础过滤
	Names      []string          `json:"names,omitempty"`      // 接口名过滤
	Namespaces []string          `json:"namespaces,omitempty"` // 命名空间过滤
	Status     []VethStatus      `json:"status,omitempty"`     // 状态过滤
	Labels     map[string]string `json:"labels,omitempty"`     // 标签过滤

	// 时间过滤
	CreatedAfter  *time.Time `json:"created_after,omitempty"`  // 创建时间之后
	CreatedBefore *time.Time `json:"created_before,omitempty"` // 创建时间之前
	UpdatedAfter  *time.Time `json:"updated_after,omitempty"`  // 更新时间之后
	UpdatedBefore *time.Time `json:"updated_before,omitempty"` // 更新时间之前

	// 网络过滤
	IPNetworks []string `json:"ip_networks,omitempty"` // IP网段过滤
}

// VethEvent veth事件
type VethEvent struct {
	// 基础信息
	ID        string    `json:"id"`        // 事件ID
	Type      EventType `json:"type"`      // 事件类型
	Timestamp time.Time `json:"timestamp"` // 事件时间

	// 对象信息
	VethName  string `json:"veth_name,omitempty"` // veth接口名
	PairID    string `json:"pair_id,omitempty"`   // veth对ID
	Namespace string `json:"namespace,omitempty"` // 命名空间

	// 事件数据
	Message string                 `json:"message"`         // 事件消息
	Data    map[string]interface{} `json:"data,omitempty"`  // 事件数据
	Error   string                 `json:"error,omitempty"` // 错误信息

	// 元数据
	Source string            `json:"source,omitempty"` // 事件源
	Labels map[string]string `json:"labels,omitempty"` // 标签
}

// EventType 事件类型
type EventType int

const (
	EventTypeUnknown         EventType = iota
	EventVethPairCreated               // veth对创建
	EventVethPairDeleted               // veth对删除
	EventVethMoved                     // veth移动到命名空间
	EventVethConfigured                // veth配置更新
	EventVethStatusChanged             // veth状态变化
	EventConnectivityChanged           // 连通性变化
	EventError                         // 错误事件
)

func (e EventType) String() string {
	switch e {
	case EventVethPairCreated:
		return "VETH_PAIR_CREATED"
	case EventVethPairDeleted:
		return "VETH_PAIR_DELETED"
	case EventVethMoved:
		return "VETH_MOVED"
	case EventVethConfigured:
		return "VETH_CONFIGURED"
	case EventVethStatusChanged:
		return "VETH_STATUS_CHANGED"
	case EventConnectivityChanged:
		return "CONNECTIVITY_CHANGED"
	case EventError:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// VethMetrics veth指标信息
type VethMetrics struct {
	// 基础指标
	TotalVethPairs       int `json:"total_veth_pairs"`       // 总veth对数
	ActiveVethPairs      int `json:"active_veth_pairs"`      // 活跃veth对数
	NamespaceVethPairs   int `json:"namespace_veth_pairs"`   // 命名空间veth对数
	OrphanVethInterfaces int `json:"orphan_veth_interfaces"` // 孤儿veth接口数

	// 状态分布
	StatusDistribution map[VethStatus]int `json:"status_distribution"` // 状态分布

	// 命名空间分布
	NamespaceDistribution map[string]int `json:"namespace_distribution"` // 命名空间分布

	// 性能指标
	AverageCreationTime time.Duration `json:"average_creation_time"` // 平均创建时间
	AverageDeletionTime time.Duration `json:"average_deletion_time"` // 平均删除时间

	// 时间戳
	CollectedAt time.Time `json:"collected_at"` // 收集时间
}
