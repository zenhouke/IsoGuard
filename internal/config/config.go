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
	Groups  []GroupConfig `mapstructure:"groups"`
}

// GroupConfig 预定义网络组配置
type GroupConfig struct {
	ID         string `mapstructure:"id"`
	Subnet     string `mapstructure:"subnet"`
	ListenPort int    `mapstructure:"listen_port"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port   int    `mapstructure:"port"`
	Mode   string `mapstructure:"mode"`
	APIKey   string `mapstructure:"api_key"`   // 简单的静态 API Key
	PublicIP string `mapstructure:"public_ip"` // 服务器公网 IP (用于下发 Endpoint)
}

// StorageConfig 持久化保存配置
type StorageConfig struct {
	Path     string `mapstructure:"path"`
	AutoSave bool   `mapstructure:"auto_save"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

// NetworkConfig 网络配置
type NetworkConfig struct {
	WireguardConfigDir string `mapstructure:"wireguard_config_dir"`
	WireguardBinary    string `mapstructure:"wireguard_binary"`
	IPPoolCIDR         string `mapstructure:"ip_pool_cidr"`
}

// Load 加载配置
func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./configs")
	viper.AddConfigPath("/etc/isoguard")

	// 设置默认值
	setDefaults()

	// 环境变量支持
	viper.SetEnvPrefix("WG")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &config, nil
}

// setDefaults 设置默认配置值
func setDefaults() {
	// 服务器默认配置
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.mode", "development")
	viper.SetDefault("server.api_key", "isoguard_secret_token") // 默认安全 Token

	// 存储默认配置
	viper.SetDefault("storage.path", "./data/isoguard.json")
	viper.SetDefault("storage.auto_save", true)

	// 日志默认配置
	viper.SetDefault("log.level", "info")
	viper.SetDefault("log.format", "text")

	// 网络默认配置
	viper.SetDefault("network.wireguard_config_dir", "/etc/wireguard")
	viper.SetDefault("network.wireguard_binary", "/usr/bin/wg")
	viper.SetDefault("network.ip_pool_cidr", "10.0.0.0/8")
}
