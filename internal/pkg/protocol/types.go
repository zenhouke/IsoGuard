package protocol

type RegisterRequest struct {
	GroupID   string `json:"group_id"`
	PublicKey string `json:"public_key"`
	Name      string `json:"name"`
	APIKey    string `json:"api_key"`
	Version   string `json:"version"`
}
type RegisterResponse struct {
	ServerPublicKey string   `json:"server_public_key"`
	ServerEndpoint  string   `json:"server_endpoint"`
	VirtualIP       string   `json:"virtual_ip"`
	AllowedIPs      []string `json:"allowed_ips"`
	DNSServers      []string `json:"dns_servers"`
	SearchDomains   []string `json:"search_domains"`
	MTU             int      `json:"mtu"`
	Keepalive       int      `json:"keepalive"`
}
type UnregisterRequest struct {
	GroupID   string `json:"group_id"`
	PublicKey string `json:"public_key"`
	APIKey    string `json:"api_key"`
}
type UnregisterResponse struct {
	Removed    bool   `json:"removed"`
	ReleasedIP string `json:"released_ip,omitempty"`
}
type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

const (
	ErrUnauthorized        = "UNAUTHORIZED"
	ErrBadRequest          = "BAD_REQUEST"
	ErrOrchestrationFailed = "ORCHESTRATION_FAILED"
	ErrInternalError       = "INTERNAL_ERROR"
)
