package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/seedpilot/seedpilot/internal/config"
)

const validYAML = `
node:
  name: my-nas
  bootstrap:
    - /dns4/seed1.example.org/tcp/4001/p2p/12D3Koo
schedule:
  interval: 30m
log:
  level: debug
downloaders:
  - type: qbittorrent
    url: http://127.0.0.1:8080
    username: admin
    password_env: QB_PASS
sites:
  - name: mysite
    base_url: https://xxx.org
    cookie_env: SITE_COOKIE
    search_path: /torrents.php?search={title}
    download_path: /download.php?id={id}
library:
  watch_dirs:
    - /downloads/torrents
`

func writeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadParsesAllSections(t *testing.T) {
	cfg, err := config.Load(writeFile(t, validYAML))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Node.Name != "my-nas" {
		t.Errorf("node.name = %q", cfg.Node.Name)
	}
	if got := time.Duration(cfg.Schedule.Interval); got != 30*time.Minute {
		t.Errorf("schedule.interval = %v", got)
	}
	if cfg.Log.Level != "debug" {
		t.Errorf("log.level = %q", cfg.Log.Level)
	}
	if len(cfg.Downloaders) != 1 || cfg.Downloaders[0].Type != "qbittorrent" {
		t.Fatalf("downloaders = %+v", cfg.Downloaders)
	}
	if cfg.Downloaders[0].Password != "QB_PASS" {
		t.Errorf("password_env = %q", cfg.Downloaders[0].Password)
	}
	if len(cfg.Sites) != 1 || cfg.Sites[0].Cookie != "SITE_COOKIE" {
		t.Fatalf("sites = %+v", cfg.Sites)
	}
	if len(cfg.Library.WatchDirs) != 1 {
		t.Fatalf("watch_dirs = %+v", cfg.Library.WatchDirs)
	}
}

func TestLoadAppliesSmartDefaults(t *testing.T) {
	cfg, err := config.Load(writeFile(t, "downloaders:\n  - type: qbittorrent\n    url: http://127.0.0.1:8080\n"))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got := time.Duration(cfg.Schedule.Interval); got != 6*time.Hour {
		t.Errorf("default interval = %v, want 6h", got)
	}
	if cfg.Log.Level != "info" {
		t.Errorf("default level = %q", cfg.Log.Level)
	}
	if cfg.Node.Name == "" {
		t.Error("node.name default (hostname) not applied")
	}
}

func TestLoadNetworkDefaults(t *testing.T) {
	cfg, err := config.Load(writeFile(t, "downloaders:\n  - type: qbittorrent\n    url: http://127.0.0.1:8080\n"))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if !cfg.Network.Enabled {
		t.Error("network.enabled default = false, want true")
	}
	if cfg.Network.MaxQueryPeers != 3 {
		t.Errorf("network.max_query_peers = %d, want 3", cfg.Network.MaxQueryPeers)
	}
	if cfg.Node.IdentityFile != "seedpilot.key" {
		t.Errorf("node.identity_file = %q, want seedpilot.key", cfg.Node.IdentityFile)
	}
}

func TestLoadExplicitNetworkSettingsSurvive(t *testing.T) {
	content := `
node:
  name: net-node
  identity_file: /tmp/custom.key
downloaders:
  - type: qbittorrent
    url: http://127.0.0.1:8080
network:
  enabled: false
  max_query_peers: 5
  listen_addrs:
    - /ip4/127.0.0.1/tcp/4001
  trusted_keys_path: /tmp/keys.txt
`
	cfg, err := config.Load(writeFile(t, content))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Network.Enabled {
		t.Error("explicit network.enabled=false was clobbered by defaults")
	}
	if cfg.Network.MaxQueryPeers != 5 {
		t.Errorf("network.max_query_peers = %d, want 5", cfg.Network.MaxQueryPeers)
	}
	if len(cfg.Network.ListenAddrs) != 1 || cfg.Network.ListenAddrs[0] != "/ip4/127.0.0.1/tcp/4001" {
		t.Errorf("network.listen_addrs = %+v", cfg.Network.ListenAddrs)
	}
	if cfg.Network.TrustedKeysPath != "/tmp/keys.txt" {
		t.Errorf("network.trusted_keys_path = %q", cfg.Network.TrustedKeysPath)
	}
	if cfg.Node.IdentityFile != "/tmp/custom.key" {
		t.Errorf("node.identity_file = %q, want /tmp/custom.key", cfg.Node.IdentityFile)
	}
}

func TestLoadWebDefaults(t *testing.T) {
	cfg, err := config.Load(writeFile(t, "downloaders:\n  - type: qbittorrent\n    url: http://127.0.0.1:8080\n"))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if !cfg.Web.Enabled {
		t.Error("web.enabled default = false, want true")
	}
	if cfg.Web.ListenAddr != "127.0.0.1:8900" {
		t.Errorf("web.listen_addr = %q, want 127.0.0.1:8900", cfg.Web.ListenAddr)
	}
	if cfg.Web.Token != "" {
		t.Errorf("web.token = %q, want empty (generated on first start)", cfg.Web.Token)
	}
}

func TestLoadExplicitWebSettingsSurvive(t *testing.T) {
	content := `
downloaders:
  - type: qbittorrent
    url: http://127.0.0.1:8080
web:
  enabled: false
  listen_addr: 0.0.0.0:9000
  token: secret-token
`
	cfg, err := config.Load(writeFile(t, content))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Web.Enabled {
		t.Error("explicit web.enabled=false was clobbered by defaults")
	}
	if cfg.Web.ListenAddr != "0.0.0.0:9000" {
		t.Errorf("web.listen_addr = %q, want 0.0.0.0:9000", cfg.Web.ListenAddr)
	}
	if cfg.Web.Token != "secret-token" {
		t.Errorf("web.token = %q, want secret-token", cfg.Web.Token)
	}
}

func TestLoadMissingFile(t *testing.T) {
	if _, err := config.Load(filepath.Join(t.TempDir(), "nope.yaml")); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestSecretRefResolve(t *testing.T) {
	t.Setenv("TEST_SECRET", "s3cret")
	ref := config.SecretRef("TEST_SECRET")
	got, err := ref.Resolve()
	if err != nil || got != "s3cret" {
		t.Fatalf("resolve = %q, %v", got, err)
	}
}

func TestSecretRefResolveMissing(t *testing.T) {
	ref := config.SecretRef("DEFINITELY_UNSET_ENV_12345")
	if _, err := ref.Resolve(); err == nil {
		t.Fatal("expected error for unset env")
	}
	empty := config.SecretRef("")
	if _, err := empty.Resolve(); err == nil {
		t.Fatal("expected error for empty ref")
	}
}

func TestValidateAcceptsValidConfig(t *testing.T) {
	cfg, err := config.Load(writeFile(t, validYAML))
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
}

func TestValidateRequiresDownloader(t *testing.T) {
	cfg, err := config.Load(writeFile(t, ""))
	if err != nil {
		t.Fatal(err)
	}
	err = cfg.Validate()
	if err == nil || !strings.Contains(err.Error(), "downloaders") {
		t.Fatalf("want downloaders error, got %v", err)
	}
}

func TestValidateRejectsUnknownDownloaderType(t *testing.T) {
	cfg, _ := config.Load(writeFile(t, "downloaders:\n  - type: foobar\n    url: http://x\n"))
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error for unknown downloader type")
	}
}

func TestValidateRejectsBadURL(t *testing.T) {
	cfg, _ := config.Load(writeFile(t, "downloaders:\n  - type: qbittorrent\n    url: \"::bad::\"\n"))
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error for bad url")
	}
}

func TestValidateSiteTemplatesRequirePlaceholders(t *testing.T) {
	cfg, _ := config.Load(writeFile(t, `
downloaders:
  - type: qbittorrent
    url: http://127.0.0.1:8080
sites:
  - name: bad
    base_url: https://xxx.org
    search_path: /torrents.php
    download_path: /download.php?id={id}
`))
	err := cfg.Validate()
	if err == nil || !strings.Contains(err.Error(), "{title}") {
		t.Fatalf("want {title} placeholder error, got %v", err)
	}
}

func TestValidateRejectsNonPositiveInterval(t *testing.T) {
	cfg := &config.Config{
		Schedule:    config.ScheduleConfig{Interval: config.Duration(-5 * time.Hour)},
		Downloaders: []config.DownloaderConfig{{Type: "qbittorrent", URL: "http://127.0.0.1:8080"}},
	}
	err := cfg.Validate()
	if err == nil || !strings.Contains(err.Error(), "schedule.interval") {
		t.Fatalf("want schedule.interval error, got %v", err)
	}
}

func TestValidateRejectsEmptyLogLevel(t *testing.T) {
	cfg := &config.Config{
		Schedule:    config.ScheduleConfig{Interval: config.Duration(time.Hour)},
		Downloaders: []config.DownloaderConfig{{Type: "qbittorrent", URL: "http://127.0.0.1:8080"}},
	}
	err := cfg.Validate()
	if err == nil || !strings.Contains(err.Error(), "log.level") {
		t.Fatalf("want log.level error, got %v", err)
	}
}

func TestValidateRejectsNonPositiveMaxQueryPeers(t *testing.T) {
	cfg := &config.Config{
		Schedule:    config.ScheduleConfig{Interval: config.Duration(time.Hour)},
		Log:         config.LogConfig{Level: "info"},
		Downloaders: []config.DownloaderConfig{{Type: "qbittorrent", URL: "http://127.0.0.1:8080"}},
		Network:     config.NetworkConfig{Enabled: true, MaxQueryPeers: 0},
	}
	err := cfg.Validate()
	if err == nil || !strings.Contains(err.Error(), "max_query_peers") {
		t.Fatalf("want network.max_query_peers error, got %v", err)
	}
}
