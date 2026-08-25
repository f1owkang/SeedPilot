package config

type Config struct {
	Node        NodeConfig         `yaml:"node"`
	Schedule    ScheduleConfig     `yaml:"schedule"`
	Log         LogConfig          `yaml:"log"`
	Downloaders []DownloaderConfig `yaml:"downloaders"`
	Sites       []SiteConfig       `yaml:"sites"`
	Library     LibraryConfig      `yaml:"library"`
	Network     NetworkConfig      `yaml:"network"`
	Web         WebConfig          `yaml:"web"`
}

type NodeConfig struct {
	Name         string   `yaml:"name"`
	Bootstrap    []string `yaml:"bootstrap"`
	IdentityFile string   `yaml:"identity_file"`
}

type NetworkConfig struct {
	Enabled         bool     `yaml:"enabled"`
	MaxQueryPeers   int      `yaml:"max_query_peers"`
	ListenAddrs     []string `yaml:"listen_addrs"`
	TrustedKeysPath string   `yaml:"trusted_keys_path"`
}

type WebConfig struct {
	Enabled    bool   `yaml:"enabled"`
	ListenAddr string `yaml:"listen_addr"`
	Token      string `yaml:"token"`
}

type ScheduleConfig struct {
	Interval Duration `yaml:"interval"`
}

type LogConfig struct {
	Level string `yaml:"level"`
}

type DownloaderConfig struct {
	Type          string    `yaml:"type"`
	URL           string    `yaml:"url"`
	Username      string    `yaml:"username"`
	Password      SecretRef `yaml:"password_env"`
	PlainPassword string    `yaml:"password,omitempty"`
}

type SiteConfig struct {
	Name         string    `yaml:"name"`
	BaseURL      string    `yaml:"base_url"`
	Cookie       SecretRef `yaml:"cookie_env"`
	PlainCookie  string    `yaml:"cookie,omitempty"`
	SearchPath   string    `yaml:"search_path"`
	DownloadPath string    `yaml:"download_path"`
}

type LibraryConfig struct {
	WatchDirs []string `yaml:"watch_dirs"`
	DataRoot  string   `yaml:"data_root"`
}
