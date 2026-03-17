package tunnel

import "time"

type Config struct {
	PrivateKey string

	ServerPublicKey string

	ServerEndpoint string

	VirtualIP string

	AllowedIPs []string

	InterfaceName string

	MTU int

	Keepalive int
}

type Stats struct {
	LastHandshake time.Time

	RxBytes int64

	TxBytes int64

	Active bool
}

type Manager interface {
	Setup(cfg *Config) error

	Teardown() error

	Stats() (*Stats, error)

	IsAlive() bool
}
