package model

import (
	"time"
)

// Group 虚拟网络组
// 每个 Group 在服务端对应一个独立的 Linux Network Namespace 和 WireGuard 接口
type Group struct {
	// 组唯一标识，例如 "default" 或 "team-a"
	ID string `json:"id"`
	// 组显示名称
	Name string `json:"name"`
	// 虚拟网段，例如 "10.10.1.0/24"
	Subnet string `json:"subnet"`
	// WireGuard 接口名，例如 "wg-default"
	Interface string `json:"interface"`
	// 所属的 Linux Network Namespace 名称，例如 "isoguard-default"
	Namespace string `json:"namespace"`
	// WireGuard 服务端私钥（base64）
	PrivateKey string `json:"private_key"`
	// WireGuard 服务端公钥（base64，由私钥推导），下发给客户端
	PublicKey string `json:"public_key"`
	// WireGuard 监听的 UDP 端口（每组独立端口，从 base_port 开始递增）
	ListenPort int `json:"listen_port"`
	// 下发给此组客户端的 DNS 服务器列表
	DNSServers []string `json:"dns_servers,omitempty"`
	// 下发给此组客户端的 DNS 搜索域
	SearchDomains []string `json:"search_domains,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Node 网络节点（VPN 客户端）
type Node struct {
	// 节点唯一 ID
	ID string `json:"id"`
	// 所属网络组 ID
	GroupID string `json:"group_id"`
	// 节点显示名称
	Name string `json:"name"`
	// 分配的虚拟 IP（无掩码，例如 "10.10.1.2"）
	VirtualIP string `json:"virtual_ip"`
	// 节点 WireGuard 公钥（base64）
	PublicKey string `json:"public_key"`
	// 节点的真实互联网地址（可选，WireGuard 握手后自动填充）
	Endpoint string `json:"endpoint,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
