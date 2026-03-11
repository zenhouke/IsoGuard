package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// Config 应用配置结构
type Config struct {
	Server  ServerConfig  `mapstructure:"server"`
	Storage StorageConfig `mapstructure:"storage"`
	Log     LogConfig     `mapstructure:"log"`
	Network NetworkConfig `mapstructure:"network"`
}

// ServerConfig 服务端配置
type ServerConfig struct {
	// 注册服务监听端口（TLS），客户端通过此端口获取 WireGuard 配置
	RegistrationPort int `mapstructure:"registration_port"`

	// 预共享 API Key，客户端注册时需携带，用于身份验证
	APIKey string `mapstructure:"api_key"`

	// 服务端公网 IP，用于生成下发给客户端的 WireGuard Endpoint
	// 留空则在启动时自动从公网 IP 检测服务获取（如 ipecho.net）
	PublicIP string `mapstructure:"public_ip"`

	// TLS 证书文件路径（PEM 格式）
	// 若 TLSCert 和 TLSKey 均为空，则服务端自动生成自签名证书
	TLSCert string `mapstructure:"tls_cert"`
	TLSKey  string `mapstructure:"tls_key"`

	// 自动生成的 TLS 证书存放目录
	TLSAutoDir string `mapstructure:"tls_auto_dir"`
}

// NetworkConfig 网络配置
type NetworkConfig struct {
	// WireGuard 数据面 UDP 端口（基础端口，多组时自动递增）
	WireguardPort int `mapstructure:"wireguard_port"`

	// 虚拟网络默认子网（每个网络组使用此子网）
	DefaultSubnet string `mapstructure:"default_subnet"`

	// WireGuard 内核配置目录
	WireguardConfigDir string `mapstructure:"wireguard_config_dir"`

	// 下发给客户端的 DNS 服务器列表
	DNSServers []string `mapstructure:"dns_servers"`

	// 下发给客户端的 DNS 搜索域（用于 split-DNS）
	SearchDomains []string `mapstructure:"search_domains"`

	// 下发给客户端的 WireGuard 接口 MTU
	MTU int `mapstructure:"mtu"`

	// 下发给客户端的 PersistentKeepalive（秒），0 表示禁用
	Keepalive int `mapstructure:"keepalive"`
}

// StorageConfig 持久化存储配置
type StorageConfig struct {
	// 数据文件路径（JSON 格式）
	Path string `mapstructure:"path"`
}

// LogConfig 日志配置
type LogConfig struct {
	// 日志级别: debug | info | warn | error
	Level string `mapstructure:"level"`
	// 日志格式: json | text
	Format string `mapstructure:"format"`
}

// Load 从配置文件或环境变量加载配置
// 搜索顺序: 当前目录 → ./configs → /etc/isoguard
// 环境变量前缀: ISOGUARD_  (例: ISOGUARD_SERVER_API_KEY)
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
		// 未找到配置文件时使用默认值继续运行
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &cfg, nil
}

// setDefaults 设置所有配置项的默认值
func setDefaults() {
	// 服务端
	viper.SetDefault("server.registration_port", 8443)
	viper.SetDefault("server.api_key", "isoguard-change-me-in-production")
	viper.SetDefault("server.public_ip", "")
	viper.SetDefault("server.tls_cert", "")
	viper.SetDefault("server.tls_key", "")
	viper.SetDefault("server.tls_auto_dir", "/var/lib/isoguard/tls")

	// 网络
	viper.SetDefault("network.wireguard_port", 51820)
	viper.SetDefault("network.default_subnet", "10.10.1.0/24")
	viper.SetDefault("network.wireguard_config_dir", "/etc/wireguard")
	viper.SetDefault("network.dns_servers", []string{"8.8.8.8", "1.1.1.1"})
	viper.SetDefault("network.search_domains", []string{})
	viper.SetDefault("network.mtu", 1420)
	viper.SetDefault("network.keepalive", 25)

	// 存储
	viper.SetDefault("storage.path", "/var/lib/isoguard/data.json")

	// 日志
	viper.SetDefault("log.level", "info")
	viper.SetDefault("log.format", "json")
}
