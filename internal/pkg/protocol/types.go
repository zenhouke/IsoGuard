// Package protocol 定义服务端与客户端之间的注册协议。
// 此包被 server 和 client 共同引用，保证双方使用相同的数据结构。
package protocol

// RegisterRequest 客户端向服务端发送的注册请求
type RegisterRequest struct {
	// 网络组 ID，空则自动归入 "default" 组
	GroupID string `json:"group_id"`
	// 客户端 WireGuard 公钥 (base64 编码)
	PublicKey string `json:"public_key"`
	// 节点显示名称（可选）
	Name string `json:"name"`
	// 预共享 API Key（身份验证）
	APIKey string `json:"api_key"`
	// 客户端版本（便于服务端兼容性判断）
	Version string `json:"version"`
}

// RegisterResponse 服务端向客户端下发的配置
type RegisterResponse struct {
	// ── WireGuard 配置 ──────────────────────────────────────────────

	// 服务端 WireGuard 公钥 (base64)
	ServerPublicKey string `json:"server_public_key"`
	// WireGuard 数据面端点，格式: "host:port"（UDP）
	ServerEndpoint string `json:"server_endpoint"`
	// 分配给此客户端的虚拟 IP（CIDR 格式，如 "10.10.1.2/24"）
	VirtualIP string `json:"virtual_ip"`
	// 客户端应通过隧道路由的网段列表
	AllowedIPs []string `json:"allowed_ips"`

	// ── DNS 配置 ────────────────────────────────────────────────────

	// VPN DNS 服务器列表（将传递给客户端本地 DNS 进程）
	DNSServers []string `json:"dns_servers"`
	// DNS 搜索域（split-DNS 匹配规则）
	SearchDomains []string `json:"search_domains"`

	// ── 连接参数 ────────────────────────────────────────────────────

	// WireGuard 接口 MTU
	MTU int `json:"mtu"`
	// PersistentKeepalive 秒数（0 表示禁用）
	Keepalive int `json:"keepalive"`
}

// ErrorResponse API 错误响应
type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// 错误代码常量
const (
	ErrUnauthorized        = "UNAUTHORIZED"
	ErrBadRequest          = "BAD_REQUEST"
	ErrOrchestrationFailed = "ORCHESTRATION_FAILED"
	ErrInternalError       = "INTERNAL_ERROR"
)
