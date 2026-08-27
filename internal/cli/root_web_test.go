package cli

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/seedpilot/seedpilot/internal/config"
	"github.com/seedpilot/seedpilot/internal/store"
)

func mustOpen(t *testing.T, path string) *store.Store {
	t.Helper()
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestRunServeMountsWebAndPersistsToken(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "sp.db")
	t.Setenv("SEEDPILOT_DB", dbPath)
	cfg := validServeConfig(t)
	cfg.Web = config.WebConfig{Enabled: true, ListenAddr: "127.0.0.1:0"}
	app := NewAppWithComponents(cfg, "", discardLogger(), mustOpen(t, dbPath), nil, io.Discard)
	ctx, cancel := context.WithCancel(context.Background())
	pass := func(c context.Context) {}
	done := make(chan error, 1)
	go func() { done <- runServe(ctx, app, time.Hour, discardLogger(), pass) }()
	time.Sleep(150 * time.Millisecond)
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "web-token.txt"))
	if err != nil || len(strings.TrimSpace(string(data))) < 32 {
		t.Fatalf("token file missing/short: %v", err)
	}
}

func TestRunServeKeepsTokenStableAcrossRestarts(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "sp.db")
	t.Setenv("SEEDPILOT_DB", dbPath)
	cfg := validServeConfig(t)
	cfg.Web = config.WebConfig{Enabled: true, ListenAddr: "127.0.0.1:0"}
	runOnce := func() string {
		app := NewAppWithComponents(cfg, "", discardLogger(), mustOpen(t, dbPath), nil, io.Discard)
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error, 1)
		go func() { done <- runServe(ctx, app, time.Hour, discardLogger(), func(c context.Context) {}) }()
		time.Sleep(150 * time.Millisecond)
		cancel()
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(dir, "web-token.txt"))
		if err != nil {
			t.Fatalf("read token file: %v", err)
		}
		return strings.TrimSpace(string(data))
	}
	first := runOnce()
	second := runOnce()
	if first == "" || first != second {
		t.Fatalf("token rotated across restarts: first=%q second=%q", first, second)
	}
}

func TestResolveWebTokenExplicitConfigWins(t *testing.T) {
	dir := t.TempDir()
	tokenFile := filepath.Join(dir, "web-token.txt")
	if err := os.WriteFile(tokenFile, []byte("stale-file-token"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := resolveWebToken("configured-token", dir)
	if err != nil {
		t.Fatal(err)
	}
	if got != "configured-token" {
		t.Fatalf("token = %q, want configured-token", got)
	}
}
