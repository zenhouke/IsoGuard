package routing

import (
	"context"
	"fmt"
	"net"
	"time"
)

type RouteManager interface {
	AddRoute(ctx context.Context, route *RouteConfig) error
	DeleteRoute(ctx context.Context, route *RouteConfig) error
	GetRoute(ctx context.Context, destination string) (*RouteInfo, error)
	ListRoutes(ctx context.Context, table int) ([]*RouteInfo, error)
	ListAllRoutes(ctx context.Context) ([]*RouteInfo, error)
	FlushTable(ctx context.Context, table int) error
	ListTables(ctx context.Context) ([]int, error)
	SetDefaultRoute(ctx context.Context, gateway string, table int) error
	GetDefaultRoute(ctx context.Context, table int) (*RouteInfo, error)
	DeleteDefaultRoute(ctx context.Context, table int) error
	AddRule(ctx context.Context, rule *RuleConfig) error
	DeleteRule(ctx context.Context, rule *RuleConfig) error
	ListRules(ctx context.Context) ([]*RuleInfo, error)
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Shutdown(ctx context.Context) error
	GetForwardManager() ForwardManager
	GetNamespaceManager() NamespaceRouteManager
}
type ForwardManager interface {
	EnableIPv4Forward() error
	IsIPv4ForwardEnabled() (bool, error)
	EnableIPv6Forward() error
	IsIPv6ForwardEnabled() (bool, error)
	EnableForwardBetweenInterfaces(from, to string) error
	DisableForwardBetweenInterfaces(from, to string) error
	EnableMasquerade(outInterface string) error
	DisableMasquerade(outInterface string) error
	EnableNAT(sourceNet, outInterface string) error
	DisableNAT(sourceNet, outInterface string) error
	AddPortForward(config *PortForwardConfig) error
	DeletePortForward(config *PortForwardConfig) error
	ListPortForwards() ([]*PortForwardConfig, error)
}
type NamespaceRouteManager interface {
	AddRouteInNamespace(ctx context.Context, namespace string, route *RouteConfig) error
	DeleteRouteInNamespace(ctx context.Context, namespace string, route *RouteConfig) error
	ListRoutesInNamespace(ctx context.Context, namespace string, table int) ([]*RouteInfo, error)
	SetDefaultRouteInNamespace(ctx context.Context, namespace, gateway string, table int) error
	GetDefaultRouteInNamespace(ctx context.Context, namespace string, table int) (*RouteInfo, error)
	AddRuleInNamespace(ctx context.Context, namespace string, rule *RuleConfig) error
	DeleteRuleInNamespace(ctx context.Context, namespace string, rule *RuleConfig) error
	ListRulesInNamespace(ctx context.Context, namespace string) ([]*RuleInfo, error)
	CreateNamespaceRoute(ctx context.Context, fromNS, toNS string, config *NamespaceRouteConfig) error
	DeleteNamespaceRoute(ctx context.Context, fromNS, toNS string, config *NamespaceRouteConfig) error
	ListNamespaceRoutes(ctx context.Context) ([]*NamespaceRouteInfo, error)
}
type RouteConfig struct {
	Destination *net.IPNet    `json:"destination"`
	Gateway     net.IP        `json:"gateway,omitempty"`
	Interface   string        `json:"interface,omitempty"`
	Table       int           `json:"table,omitempty"`
	Priority    int           `json:"priority,omitempty"`
	Metric      int           `json:"metric,omitempty"`
	Type        RouteType     `json:"type,omitempty"`
	Protocol    RouteProtocol `json:"protocol,omitempty"`
	Scope       RouteScope    `json:"scope,omitempty"`
	Source      *net.IPNet    `json:"source,omitempty"`
	Comment     string        `json:"comment,omitempty"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}
type RouteInfo struct {
	*RouteConfig
	State          RouteState `json:"state"`
	Flags          RouteFlags `json:"flags"`
	UseCount       int        `json:"use_count,omitempty"`
	InterfaceIndex int        `json:"interface_index,omitempty"`
	LastUsed       *time.Time `json:"last_used,omitempty"`
	LastUpdated    time.Time  `json:"last_updated"`
}
type RuleConfig struct {
	Priority     int        `json:"priority"`
	Source       *net.IPNet `json:"source,omitempty"`
	Destination  *net.IPNet `json:"destination,omitempty"`
	InInterface  string     `json:"in_interface,omitempty"`
	OutInterface string     `json:"out_interface,omitempty"`
	TOS          int        `json:"tos,omitempty"`
	FwMark       int        `json:"fwmark,omitempty"`
	FwMask       int        `json:"fwmask,omitempty"`
	Table        int        `json:"table,omitempty"`
	Action       RuleAction `json:"action"`
	Flow         int        `json:"flow,omitempty"`
	Comment      string     `json:"comment,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
type RuleInfo struct {
	*RuleConfig
	State       RuleState `json:"state"`
	LastUpdated time.Time `json:"last_updated"`
}
type PortForwardConfig struct {
	Protocol        string    `json:"protocol"`
	SourcePort      int       `json:"source_port"`
	TargetAddress   string    `json:"target_address"`
	TargetPort      int       `json:"target_port"`
	Interface       string    `json:"interface,omitempty"`
	SourceAddresses []string  `json:"source_addresses,omitempty"`
	Comment         string    `json:"comment,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
type NamespaceRouteConfig struct {
	SourceNetwork *net.IPNet     `json:"source_network"`
	TargetNetwork *net.IPNet     `json:"target_network"`
	VethPair      VethPairConfig `json:"veth_pair"`
	Routes        []RouteConfig  `json:"routes"`
	Comment       string         `json:"comment,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}
type VethPairConfig struct {
	Name1 string `json:"name1"`
	Name2 string `json:"name2"`
	IP1   string `json:"ip1,omitempty"`
	IP2   string `json:"ip2,omitempty"`
}
type NamespaceRouteInfo struct {
	*NamespaceRouteConfig
	FromNamespace string     `json:"from_namespace"`
	ToNamespace   string     `json:"to_namespace"`
	State         RouteState `json:"state"`
	LastUpdated   time.Time  `json:"last_updated"`
}
type RouteType int

const (
	RouteTypeUnicast RouteType = iota
	RouteTypeLocal
	RouteTypeBroadcast
	RouteTypeMulticast
	RouteTypeBlackhole
	RouteTypeUnreachable
	RouteTypeProhibit
	RouteTypeThrow
)

type RouteProtocol int

const (
	RouteProtocolUnspec   RouteProtocol = 0
	RouteProtocolRedirect RouteProtocol = 1
	RouteProtocolKernel   RouteProtocol = 2
	RouteProtocolBoot     RouteProtocol = 3
	RouteProtocolStatic   RouteProtocol = 4
	RouteProtocolGated    RouteProtocol = 8
	RouteProtocolRA       RouteProtocol = 9
	RouteProtocolMRT      RouteProtocol = 10
	RouteProtocolZebra    RouteProtocol = 11
	RouteProtocolBird     RouteProtocol = 12
	RouteProtocolDNrouted RouteProtocol = 13
	RouteProtocolXorp     RouteProtocol = 14
	RouteProtocolNTK      RouteProtocol = 15
	RouteProtocolDHCP     RouteProtocol = 16
	RouteProtocolMrouted  RouteProtocol = 17
	RouteProtocolBabel    RouteProtocol = 42
)

type RouteScope int

const (
	RouteScopeUniverse RouteScope = iota
	RouteScopeSite
	RouteScopeLink
	RouteScopeHost
	RouteScopeNowhere
)

type RouteState string

const (
	RouteStateActive   RouteState = "active"
	RouteStateInactive RouteState = "inactive"
	RouteStateError    RouteState = "error"
	RouteStatePending  RouteState = "pending"
)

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

type RuleAction int

const (
	RuleActionToTable RuleAction = iota
	RuleActionGoto
	RuleActionNop
	RuleActionUnreachable
	RuleActionProhibit
	RuleActionBlackhole
)

type RuleState string

const (
	RuleStateActive   RuleState = "active"
	RuleStateInactive RuleState = "inactive"
	RuleStateError    RuleState = "error"
)

type ManagerOptions struct {
	DefaultTable      int           `json:"default_table,omitempty"`
	EnableIPv4Forward bool          `json:"enable_ipv4_forward,omitempty"`
	EnableIPv6Forward bool          `json:"enable_ipv6_forward,omitempty"`
	MaxRoutes         int           `json:"max_routes,omitempty"`
	MaxRules          int           `json:"max_rules,omitempty"`
	MaxPortForwards   int           `json:"max_port_forwards,omitempty"`
	MetricsEnabled    bool          `json:"metrics_enabled,omitempty"`
	MetricsInterval   time.Duration `json:"metrics_interval,omitempty"`
	EventsEnabled     bool          `json:"events_enabled,omitempty"`
	EventBufferSize   int           `json:"event_buffer_size,omitempty"`
	ConfigDir         string        `json:"config_dir,omitempty"`
	LogLevel          string        `json:"log_level,omitempty"`
	LogFile           string        `json:"log_file,omitempty"`
}
type Event struct {
	Type      EventType   `json:"type"`
	Route     *RouteInfo  `json:"route,omitempty"`
	Rule      *RuleInfo   `json:"rule,omitempty"`
	Message   string      `json:"message"`
	Timestamp time.Time   `json:"timestamp"`
	Data      interface{} `json:"data,omitempty"`
}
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
const (
	DefaultTable           = 254
	LocalTable             = 255
	DefaultMetricsInterval = 30 * time.Second
	DefaultEventBufferSize = 1000
	MaxTableID             = 2147483647
)

func ParseDestination(dest string) (*net.IPNet, error) {
	if dest == "default" || dest == "0.0.0.0/0" || dest == "::/0" {
		return nil, nil
	}
	_, ipNet, err := net.ParseCIDR(dest)
	if err != nil {
		ip := net.ParseIP(dest)
		if ip == nil {
			return nil, fmt.Errorf("invalid destination: %s", dest)
		}
		if ip.To4() != nil {
			ipNet = &net.IPNet{IP: ip, Mask: net.CIDRMask(32, 32)}
		} else {
			ipNet = &net.IPNet{IP: ip, Mask: net.CIDRMask(128, 128)}
		}
	}
	return ipNet, nil
}
func FormatDestination(dest *net.IPNet) string {
	if dest == nil {
		return "default"
	}
	return dest.String()
}
func IsDefaultRoute(dest *net.IPNet) bool {
	if dest == nil {
		return true
	}
	ones, bits := dest.Mask.Size()
	return ones == 0 && (bits == 32 || bits == 128)
}
func RouteTypeToNetlink(rt RouteType) int {
	switch rt {
	case RouteTypeUnicast:
		return 1
	case RouteTypeLocal:
		return 2
	case RouteTypeBroadcast:
		return 3
	case RouteTypeMulticast:
		return 5
	case RouteTypeBlackhole:
		return 6
	case RouteTypeUnreachable:
		return 7
	case RouteTypeProhibit:
		return 8
	case RouteTypeThrow:
		return 9
	default:
		return 1
	}
}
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
