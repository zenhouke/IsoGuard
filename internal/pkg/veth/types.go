package veth

import (
	"time"
)
type VethStatus int
const (
	VethStatusUnknown VethStatus = iota
	VethStatusDown
	VethStatusUp
	VethStatusError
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
type VethStatusInfo struct {
	Name      string           `json:"name"`
	Namespace string           `json:"namespace"`
	Interface *InterfaceStatus `json:"interface"`
	UpdatedAt time.Time        `json:"updated_at"`
}
type VethPairConfig struct {
	Name1 string `json:"name1"`
	Name2 string `json:"name2"`
	MTU   int    `json:"mtu"`
	Interface1 *VethInterfaceConfig `json:"interface1,omitempty"`
	Interface2 *VethInterfaceConfig `json:"interface2,omitempty"`
	Description string            `json:"description,omitempty"`
	Labels      map[string]string `json:"labels,omitempty"`
	CreatedBy   string            `json:"created_by,omitempty"`
}
type VethInterfaceConfig struct {
	IPAddresses []string `json:"ip_addresses,omitempty"`
	Gateway     string   `json:"gateway,omitempty"`
	Up bool `json:"up"`
	Namespace string `json:"namespace,omitempty"`
	MAC        string `json:"mac,omitempty"`
	Master     string `json:"master,omitempty"`
	Alias      string `json:"alias,omitempty"`
	TxQueueLen int    `json:"tx_queue_len,omitempty"`
}
type VethPair struct {
	ID    string `json:"id"`
	Name1 string `json:"name1"`
	Name2 string `json:"name2"`
	MTU   int    `json:"mtu"`
	Config *VethPairConfig `json:"config"`
	Status VethStatus `json:"status"`
	Interface1Status *InterfaceStatus `json:"interface1_status,omitempty"`
	Interface2Status *InterfaceStatus `json:"interface2_status,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
type InterfaceStatus struct {
	Name        string          `json:"name"`
	State       string          `json:"state"`
	MTU         int             `json:"mtu"`
	MAC         string          `json:"mac"`
	IPAddresses []string        `json:"ip_addresses"`
	Namespace   string          `json:"namespace,omitempty"`
	Master      string          `json:"master,omitempty"`
	Index       int             `json:"index"`
	Type        string          `json:"type"`
	Flags       []string        `json:"flags"`
	Statistics  *InterfaceStats `json:"statistics,omitempty"`
	LastSeen    time.Time       `json:"last_seen"`
}
type InterfaceStats struct {
	RxPackets uint64 `json:"rx_packets"`
	RxBytes   uint64 `json:"rx_bytes"`
	RxErrors  uint64 `json:"rx_errors"`
	RxDropped uint64 `json:"rx_dropped"`
	TxPackets uint64 `json:"tx_packets"`
	TxBytes   uint64 `json:"tx_bytes"`
	TxErrors  uint64 `json:"tx_errors"`
	TxDropped uint64 `json:"tx_dropped"`
}
type NamespaceVethConfig struct {
	PairName string `json:"pair_name"`
	Namespace1 string `json:"namespace1"`
	Namespace2 string `json:"namespace2"`
	InterfaceName1 string `json:"interface_name1"`
	InterfaceName2 string `json:"interface_name2"`
	Network1 *NamespaceNetworkConfig `json:"network1,omitempty"`
	Network2 *NamespaceNetworkConfig `json:"network2,omitempty"`
	MTU         int               `json:"mtu,omitempty"`
	Description string            `json:"description,omitempty"`
	Labels      map[string]string `json:"labels,omitempty"`
}
type NamespaceNetworkConfig struct {
	IPAddress string   `json:"ip_address,omitempty"`
	Gateway   string   `json:"gateway,omitempty"`
	Routes    []string `json:"routes,omitempty"`
	DNS []string `json:"dns,omitempty"`
	EnableIPForward bool `json:"enable_ip_forward,omitempty"`
}
type NamespaceVethPair struct {
	ID       string `json:"id"`
	PairName string `json:"pair_name"`
	Namespace1     string `json:"namespace1"`
	Namespace2     string `json:"namespace2"`
	InterfaceName1 string `json:"interface_name1"`
	InterfaceName2 string `json:"interface_name2"`
	Config *NamespaceVethConfig `json:"config"`
	Status       VethStatus        `json:"status"`
	Interface1   *InterfaceStatus  `json:"interface1,omitempty"`
	Interface2   *InterfaceStatus  `json:"interface2,omitempty"`
	Connectivity *ConnectivityInfo `json:"connectivity,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
type ConnectivityInfo struct {
	Connected    bool      `json:"connected"`
	LastPingTime time.Time `json:"last_ping"`
	RTT          int64     `json:"rtt_ms"`
	PacketLoss   float64   `json:"packet_loss"`
	LastChecked  time.Time `json:"last_checked"`
}
type VethFilter struct {
	Names      []string          `json:"names,omitempty"`
	Namespaces []string          `json:"namespaces,omitempty"`
	Status     []VethStatus      `json:"status,omitempty"`
	Labels     map[string]string `json:"labels,omitempty"`
	CreatedAfter  *time.Time `json:"created_after,omitempty"`
	CreatedBefore *time.Time `json:"created_before,omitempty"`
	UpdatedAfter  *time.Time `json:"updated_after,omitempty"`
	UpdatedBefore *time.Time `json:"updated_before,omitempty"`
	IPNetworks []string `json:"ip_networks,omitempty"`
}
type VethEvent struct {
	ID        string    `json:"id"`
	Type      EventType `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	VethName  string `json:"veth_name,omitempty"`
	PairID    string `json:"pair_id,omitempty"`
	Namespace string `json:"namespace,omitempty"`
	Message string                 `json:"message"`
	Data    map[string]interface{} `json:"data,omitempty"`
	Error   string                 `json:"error,omitempty"`
	Source string            `json:"source,omitempty"`
	Labels map[string]string `json:"labels,omitempty"`
}
type EventType int
const (
	EventTypeUnknown EventType = iota
	EventVethPairCreated
	EventVethPairDeleted
	EventVethMoved
	EventVethConfigured
	EventVethStatusChanged
	EventConnectivityChanged
	EventError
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
type VethMetrics struct {
	TotalVethPairs       int `json:"total_veth_pairs"`
	ActiveVethPairs      int `json:"active_veth_pairs"`
	NamespaceVethPairs   int `json:"namespace_veth_pairs"`
	OrphanVethInterfaces int `json:"orphan_veth_interfaces"`
	StatusDistribution map[VethStatus]int `json:"status_distribution"`
	NamespaceDistribution map[string]int `json:"namespace_distribution"`
	AverageCreationTime time.Duration `json:"average_creation_time"`
	AverageDeletionTime time.Duration `json:"average_deletion_time"`
	CollectedAt time.Time `json:"collected_at"`
}
