package downloader_test

import (
	"testing"

	"github.com/seedpilot/seedpilot/internal/config"
	"github.com/seedpilot/seedpilot/internal/downloader"
)

func TestNewUnknownType(t *testing.T) {
	if _, err := downloader.New(config.DownloaderConfig{Type: "aria3", URL: "http://x"}); err == nil {
		t.Fatal("expected error for unknown type")
	}
}

func TestNewRequiresPasswordEnv(t *testing.T) {
	if _, err := downloader.New(config.DownloaderConfig{Type: "qbittorrent", URL: "http://x", Password: "DEFINITELY_UNSET_ENV_XYZ"}); err == nil {
		t.Fatal("expected error for unresolvable password env")
	}
}

func TestNewQbittorrentWithEmptyPasswordAllowed(t *testing.T) {
	c, err := downloader.New(config.DownloaderConfig{Type: "qbittorrent", URL: "http://127.0.0.1:1"})
	if err != nil || c == nil {
		t.Fatalf("c=%v err=%v", c, err)
	}
}

func TestNewTransmission(t *testing.T) {
	t.Setenv("TR_PASS", "p")
	c, err := downloader.New(config.DownloaderConfig{Type: "transmission", URL: "http://127.0.0.1:9091", Password: "TR_PASS"})
	if err != nil || c == nil {
		t.Fatalf("c=%v err=%v", c, err)
	}
}
