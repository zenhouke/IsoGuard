package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// Config is the root configuration structure.
type Config struct {
	Server  ServerConfig  `mapstructure:"server"`
	Storage StorageConfig `mapstructure:"storage"`
	Log     LogConfig     `mapstructure:"log"`
	Network NetworkConfig `mapstructure:"network"`
}

// ServerConfig holds server-related settings.
type ServerConfig struct {
	// RegistrationPort is the TCP port for client registration.
	RegistrationPort int `mapstructure:"registration_port"`
	// APIKey is used to authenticate API requests.
	APIKey string `mapstructure:"api_key"`
	// PublicIP is the public IP address advertised to clients.
	PublicIP string `mapstructure:"public_ip"`
	// TLSCert and TLSKey are paths to the TLS certificate and key.
	TLSCert string `mapstructure:"tls_cert"`
	TLSKey  string `mapstructure:"tls_key"`
	// TLSAutoDir is the directory for auto-generated TLS certificates.
	TLSAutoDir string `mapstructure:"tls_auto_dir"`
}

// NetworkConfig holds WireGuard and network settings.
type NetworkConfig struct {
	// WireguardPort is the UDP port for WireGuard.
	WireguardPort int `mapstructure:"wireguard_port"`
	// DefaultSubnet is the default CIDR for client allocations.
	DefaultSubnet string `mapstructure:"default_subnet"`
	// WireguardConfigDir is where WireGuard config files are stored.
	WireguardConfigDir string `mapstructure:"wireguard_config_dir"`
	// DNSServers are DNS servers pushed to clients.
	DNSServers []string `mapstructure:"dns_servers"`
	// SearchDomains are DNS search domains for clients.
	SearchDomains []string `mapstructure:"search_domains"`
	// MTU is the tunnel MTU.
	MTU int `mapstructure:"mtu"`
	// Keepalive is the persistent keepalive interval in seconds.
	Keepalive int `mapstructure:"keepalive"`
}

// StorageConfig holds storage path settings.
type StorageConfig struct {
	// Path is the path to the data file (e.g. JSON).
	Path string `mapstructure:"path"`
}

// LogConfig holds logging settings.
type LogConfig struct {
	// Level is the log level (e.g. info, debug).
	Level string `mapstructure:"level"`
	// Format is the log format (e.g. json, text).
	Format string `mapstructure:"format"`
}

// Load reads configuration from file and environment, then returns a Config.
func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./configs")
	viper.AddConfigPath("/etc/isoguard")

	setDefaults()

	viper.SetEnvPrefix("ISOGUARD")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &cfg, nil
}

func setDefaults() {
	// Server defaults
	viper.SetDefault("server.registration_port", 8443)
	viper.SetDefault("server.api_key", "isoguard-change-me-in-production")
	viper.SetDefault("server.public_ip", "")
	viper.SetDefault("server.tls_cert", "")
	viper.SetDefault("server.tls_key", "")
	viper.SetDefault("server.tls_auto_dir", "/var/lib/isoguard/tls")

	// Network defaults
	viper.SetDefault("network.wireguard_port", 51820)
	viper.SetDefault("network.default_subnet", "10.10.1.0/24")
	viper.SetDefault("network.wireguard_config_dir", "/etc/wireguard")
	viper.SetDefault("network.dns_servers", []string{"8.8.8.8", "1.1.1.1"})
	viper.SetDefault("network.search_domains", []string{})
	viper.SetDefault("network.mtu", 1360)
	viper.SetDefault("network.keepalive", 25)

	// Storage defaults
	viper.SetDefault("storage.path", "/var/lib/isoguard/data.json")

	// Log defaults
	viper.SetDefault("log.level", "info")
	viper.SetDefault("log.format", "json")
}
