package model

import (
	"time"
)
type Group struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Subnet string `json:"subnet"`
	Interface string `json:"interface"`
	Namespace string `json:"namespace"`
	BridgeHostIP string `json:"bridge_host_ip,omitempty"`
	BridgeNSIP string `json:"bridge_ns_ip,omitempty"`
	PrivateKey string `json:"private_key"`
	PublicKey string `json:"public_key"`
	ListenPort int `json:"listen_port"`
	DNSServers []string `json:"dns_servers,omitempty"`
	SearchDomains []string `json:"search_domains,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
type Node struct {
	ID string `json:"id"`
	GroupID string `json:"group_id"`
	Name string `json:"name"`
	VirtualIP string `json:"virtual_ip"`
	PublicKey string `json:"public_key"`
	Endpoint string `json:"endpoint,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
