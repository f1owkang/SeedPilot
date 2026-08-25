package web

type DownloaderTest struct {
	Type     string `json:"type"`
	URL      string `json:"url"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type SiteTest struct {
	Name         string `json:"name"`
	BaseURL      string `json:"base_url"`
	Cookie       string `json:"cookie"`
	SearchPath   string `json:"search_path"`
	DownloadPath string `json:"download_path"`
}

type WizardPayload struct {
	Downloader      DownloaderTest `json:"downloader"`
	Sites           []SiteTest     `json:"sites"`
	IntervalMinutes int            `json:"interval_minutes"`
	DataRoot        string         `json:"data_root"`
}

type TestResult struct {
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
	Count  int64  `json:"count"`
}
