package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

type ClientConfig struct {
	Server ServerSection `toml:"server"`
	Client ClientSection `toml:"client"`
}

type ServerSection struct {
	Endpoint string `toml:"endpoint"`

	APIKey string `toml:"api_key"`

	Group string `toml:"group"`

	CertFingerprint string `toml:"cert_fingerprint"`
}

type ClientSection struct {
	Name string `toml:"name"`

	StateDir string `toml:"state_dir"`

	InterfaceName string `toml:"interface_name"`
}

func Load(path string) (*ClientConfig, error) {

	path = expandHome(path)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read config file %q: %w", path, err)
	}
	var cfg ClientConfig
	if _, err := toml.Decode(string(data), &cfg); err != nil {
		return nil, fmt.Errorf("parse config file %q: %w", path, err)
	}
	cfg.applyDefaults()
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}
	return &cfg, nil
}

func (c *ClientConfig) Validate() error {
	if c.Server.Endpoint == "" {
		return fmt.Errorf("[server] endpoint is required (e.g. \"1.2.3.4:8443\")")
	}
	if c.Server.APIKey == "" {
		return fmt.Errorf("[server] api_key is required")
	}
	return nil
}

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

func DefaultConfigPath() string {
	return expandHome("~/.config/isoguard/client.conf")
}
