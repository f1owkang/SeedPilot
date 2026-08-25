package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

func Load(path string) (*Config, error) {
	cfg := &Config{}
	applyDefaults(cfg)
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	if err := yaml.Unmarshal(raw, cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	return cfg, nil
}

func applyDefaults(c *Config) {
	if c.Node.Name == "" {
		if host, err := os.Hostname(); err == nil && host != "" {
			c.Node.Name = host
		} else {
			c.Node.Name = "seedpilot"
		}
	}
	if c.Node.IdentityFile == "" {
		c.Node.IdentityFile = "seedpilot.key"
	}
	if c.Schedule.Interval == 0 {
		c.Schedule.Interval = Duration(6 * time.Hour)
	}
	if c.Log.Level == "" {
		c.Log.Level = "info"
	}
	c.Network.Enabled = true
	if c.Network.MaxQueryPeers == 0 {
		c.Network.MaxQueryPeers = 3
	}
	c.Web.Enabled = true
	if c.Web.ListenAddr == "" {
		c.Web.ListenAddr = "127.0.0.1:8900"
	}
}
