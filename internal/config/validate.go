package config

import (
	"fmt"
	"net/url"
	"strings"
	"time"
)

func (c *Config) Validate() error {
	if len(c.Downloaders) == 0 {
		return fmt.Errorf("at least one downloaders entry is required")
	}
	for i, d := range c.Downloaders {
		switch d.Type {
		case "qbittorrent", "transmission":
		default:
			return fmt.Errorf("downloaders[%d].type %q: want qbittorrent or transmission", i, d.Type)
		}
		u, err := url.Parse(d.URL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return fmt.Errorf("downloaders[%d].url %q: invalid http(s) url", i, d.URL)
		}
	}
	if c.Schedule.Interval <= 0 {
		return fmt.Errorf("schedule.interval %s: must be positive", time.Duration(c.Schedule.Interval))
	}
	for i, s := range c.Sites {
		bu, err := url.Parse(s.BaseURL)
		if err != nil || (bu.Scheme != "http" && bu.Scheme != "https") || bu.Host == "" {
			return fmt.Errorf("sites[%d].base_url %q: invalid http(s) url", i, s.BaseURL)
		}
		if !strings.Contains(s.SearchPath, "{title}") {
			return fmt.Errorf("sites[%d].search_path: missing {title} placeholder", i)
		}
		if !strings.Contains(s.DownloadPath, "{id}") {
			return fmt.Errorf("sites[%d].download_path: missing {id} placeholder", i)
		}
	}
	switch c.Log.Level {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("log.level %q: want debug|info|warn|error", c.Log.Level)
	}
	if c.Network.Enabled && c.Network.MaxQueryPeers < 1 {
		return fmt.Errorf("network.max_query_peers %d: must be >= 1 when network enabled", c.Network.MaxQueryPeers)
	}
	return nil
}
