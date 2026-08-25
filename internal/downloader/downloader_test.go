package downloader_test

import (
	"context"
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

func TestNewWithCredentialsRejectsUnknownType(t *testing.T) {
	if _, err := downloader.NewWithCredentials("aria3", "http://x", "", ""); err == nil {
		t.Fatal("expected error for unknown type")
	}
}

func TestNewWithCredentialsBuildsWorkingClient(t *testing.T) {
	f := newFakeQB(t, []map[string]any{
		{"hash": "aaa", "name": "A", "size": 111, "state": "stalledUP"},
	})
	c, err := downloader.NewWithCredentials("qbittorrent", f.srv.URL, "admin", "secret")
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.ListTorrents(context.Background())
	if err != nil || len(got) != 1 {
		t.Fatalf("len=%d err=%v", len(got), err)
	}
}

func TestPlainPasswordTakesPrecedenceOverSecretRef(t *testing.T) {
	f := newFakeQB(t, nil)
	c, err := downloader.New(config.DownloaderConfig{
		Type:          "qbittorrent",
		URL:           f.srv.URL,
		Username:      "admin",
		Password:      "DEFINITELY_UNSET_ENV_WIZARD",
		PlainPassword: "plain-pw",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.ListTorrents(context.Background()); err != nil {
		t.Fatal(err)
	}
}
