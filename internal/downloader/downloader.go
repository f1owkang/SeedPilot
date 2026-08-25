package downloader

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/seedpilot/seedpilot/internal/config"
)

type State string

const (
	StateSeeding     State = "seeding"
	StateDownloading State = "downloading"
	StatePaused      State = "paused"
	StateUnknown     State = "unknown"
)

type Torrent struct {
	InfoHash string
	Name     string
	Size     int64
	State    State
}

type Client interface {
	ListTorrents(ctx context.Context) ([]Torrent, error)
	AddTorrent(ctx context.Context, data []byte, savePath string) error
	TorrentState(ctx context.Context, infoHash string) (State, error)
}

func New(cfg config.DownloaderConfig) (Client, error) {
	switch cfg.Type {
	case "qbittorrent":
	case "transmission":
	default:
		return nil, fmt.Errorf("downloader type %q: want qbittorrent or transmission", cfg.Type)
	}
	password := ""
	if cfg.Password != "" {
		resolved, err := cfg.Password.Resolve()
		if err != nil {
			return nil, err
		}
		password = resolved
	}
	httpClient := &http.Client{Timeout: 30 * time.Second}
	switch cfg.Type {
	case "qbittorrent":
		return newQBittorrent(httpClient, cfg.URL, cfg.Username, password), nil
	default:
		return newTransmission(httpClient, cfg.URL, cfg.Username, password), nil
	}
}
