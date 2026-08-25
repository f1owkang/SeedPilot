package config

type Config struct {
	Node        NodeConfig         `yaml:"node"`
	Schedule    ScheduleConfig     `yaml:"schedule"`
	Log         LogConfig          `yaml:"log"`
	Downloaders []DownloaderConfig `yaml:"downloaders"`
	Sites       []SiteConfig       `yaml:"sites"`
	Library     LibraryConfig      `yaml:"library"`
}

type NodeConfig struct {
	Name      string   `yaml:"name"`
	Bootstrap []string `yaml:"bootstrap"`
}

type ScheduleConfig struct {
	Interval Duration `yaml:"interval"`
}

type LogConfig struct {
	Level string `yaml:"level"`
}

type DownloaderConfig struct {
	Type     string    `yaml:"type"`
	URL      string    `yaml:"url"`
	Username string    `yaml:"username"`
	Password SecretRef `yaml:"password_env"`
}

type SiteConfig struct {
	Name         string    `yaml:"name"`
	BaseURL      string    `yaml:"base_url"`
	Cookie       SecretRef `yaml:"cookie_env"`
	SearchPath   string    `yaml:"search_path"`
	DownloadPath string    `yaml:"download_path"`
}

type LibraryConfig struct {
	WatchDirs []string `yaml:"watch_dirs"`
	DataRoot  string   `yaml:"data_root"`
}
