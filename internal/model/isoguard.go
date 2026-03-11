package model

import (
	"time"
)

// Group 虚拟网络组
type Group struct {
	ID        string    `json:"id"`        // 组 ID, e.g. "group-1"
	Name      string    `json:"name"`      // 组名称
	Subnet    string    `json:"subnet"`    // 分配的虚拟网段, e.g. "10.10.0.0/16"
	Interface  string    `json:"interface"` // WireGuard 接口名, e.g. "wg0"
	PrivateKey string    `json:"private_key"`
	PublicKey  string    `json:"public_key"`
	ListenPort int       `json:"listen_port"` // 监听端口
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Node 网络节点 (客户端)
type Node struct {
	ID        string    `json:"id"`         // 节点 ID
	GroupID   string    `json:"group_id"`   // 所属组 ID
	Name      string    `json:"name"`       // 节点名称
	VirtualIP string    `json:"virtual_ip"` // 分配的虚拟 IP, e.g. "10.10.0.2"
	PublicKey string    `json:"public_key"` // WireGuard 公钥
	Endpoint  string    `json:"endpoint"`   // 节点的真实地址 (可选)
	CreatedAt time.Time `json:"created_at"`
}
