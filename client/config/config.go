// Package config 负责加载和解析 IsoGuard 客户端配置文件。
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// ClientConfig 客户端完整配置
type ClientConfig struct {
	Server ServerSection `toml:"server"`
	Client ClientSection `toml:"client"`
}

// ServerSection 服务端连接参数
type ServerSection struct {
	// 服务端注册端点（TLS），格式: "host:port"，例: "1.2.3.4:8443"
	Endpoint string `toml:"endpoint"`

	// 预共享 API Key（与服务端 server.api_key 必须一致）
	APIKey string `toml:"api_key"`

	// 加入的网络组（留空默认 "default"）
	Group string `toml:"group"`

	// 服务端 TLS 证书 SHA-256 指纹（冒号分隔的十六进制）
	// 用于自签名证书的证书锁定（Certificate Pinning），防止中间人攻击
	// 填入服务端启动日志中打印的 fingerprint 值
	// 留空则使用系统 CA 验证（适用于 Let's Encrypt 等受信证书）
	CertFingerprint string `toml:"cert_fingerprint"`
}

// ClientSection 客户端本地参数
type ClientSection struct {
	// 节点显示名称（显示在服务端管理列表中）
	// 留空则自动使用主机名
	Name string `toml:"name"`

	// 客户端状态目录，用于存储：
	//   - WireGuard 私钥（privkey）
	//   - 缓存的服务端配置（last_config.json）
	// 默认: ~/.config/isoguard
	StateDir string `toml:"state_dir"`

	// WireGuard 接口名
	// Linux 默认: "wg-isoguard"
	// macOS/Windows 由 wireguard-go 自动命名
	InterfaceName string `toml:"interface_name"`
}

// Load 从指定路径加载客户端配置文件（TOML 格式）
func Load(path string) (*ClientConfig, error) {
	// 展开 ~ 路径
	path = expandHome(path)

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read config file %q: %w", path, err)
	}

	var cfg ClientConfig
	if _, err := toml.Decode(string(data), &cfg); err != nil {
		return nil, fmt.Errorf("parse config file %q: %w", path, err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	// 填充默认值
	cfg.applyDefaults()

	return &cfg, nil
}

// Validate 校验必填字段
func (c *ClientConfig) Validate() error {
	if c.Server.Endpoint == "" {
		return fmt.Errorf("[server] endpoint is required (e.g. \"1.2.3.4:8443\")")
	}
	if c.Server.APIKey == "" {
		return fmt.Errorf("[server] api_key is required")
	}
	return nil
}

// applyDefaults 填充可选字段的默认值
func (c *ClientConfig) applyDefaults() {
	if c.Server.Group == "" {
		c.Server.Group = "default"
	}
	if c.Client.StateDir == "" {
		c.Client.StateDir = expandHome("~/.config/isoguard")
	} else {
		c.Client.StateDir = expandHome(c.Client.StateDir)
	}
	if c.Client.InterfaceName == "" {
		c.Client.InterfaceName = "wg-isoguard"
	}
	if c.Client.Name == "" {
		hostname, err := os.Hostname()
		if err == nil {
			c.Client.Name = hostname
		} else {
			c.Client.Name = "isoguard-node"
		}
	}
}

// expandHome 将路径中的 ~ 替换为用户 home 目录
func expandHome(path string) string {
	if !strings.HasPrefix(path, "~") {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return filepath.Join(home, path[1:])
}

// DefaultConfigPath 返回默认配置文件路径
func DefaultConfigPath() string {
	return expandHome("~/.config/isoguard/client.conf")
}
