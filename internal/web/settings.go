package web

type ConfigView struct {
	IntervalMinutes int      `json:"interval_minutes"`
	DataRoot        string   `json:"data_root"`
	NetworkEnabled  bool     `json:"network_enabled"`
	Bootstrap       []string `json:"bootstrap"`
}

type SettingsPayload struct {
	IntervalMinutes int    `json:"interval_minutes"`
	DataRoot        string `json:"data_root"`
	NetworkEnabled  *bool  `json:"network_enabled,omitempty"`
}
