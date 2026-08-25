package cli

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/seedpilot/seedpilot/internal/config"
	"github.com/seedpilot/seedpilot/internal/store"
)

func TestRecordFromMappingAcceptsVariableLengthHashes(t *testing.T) {
	r, err := recordFromMapping(store.MappingRecord{
		HashA:     strings.Repeat("ab", 20),
		HashB:     strings.Repeat("cd", 20),
		SizeBytes: 5,
		Title:     "T",
		Sig:       make([]byte, ed25519.SignatureSize),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.HashA) != 20 || len(r.HashB) != 20 || r.Title != "T" || r.Size != 5 {
		t.Fatalf("unexpected record: %+v", r)
	}
	if !bytes.Equal(r.Sig[:], make([]byte, ed25519.SignatureSize)) {
		t.Fatal("signature not restored")
	}
}

func TestRecordFromMappingSkipsShortHash(t *testing.T) {
	if _, err := recordFromMapping(store.MappingRecord{HashA: strings.Repeat("ab", 10), HashB: strings.Repeat("cd", 20)}); err == nil {
		t.Fatal("expected short HashA row to be skipped")
	}
	if _, err := recordFromMapping(store.MappingRecord{HashA: strings.Repeat("ab", 20), HashB: strings.Repeat("cd", 10)}); err == nil {
		t.Fatal("expected short HashB row to be skipped")
	}
}

func TestRecordFromMappingSkipsUndecodableHash(t *testing.T) {
	if _, err := recordFromMapping(store.MappingRecord{HashA: "zznothex", HashB: strings.Repeat("cd", 20)}); err == nil {
		t.Fatal("expected undecodable HashA row to be skipped")
	}
}

func TestRecordFromMappingSkipsShortSig(t *testing.T) {
	if _, err := recordFromMapping(store.MappingRecord{
		HashA: strings.Repeat("ab", 20),
		HashB: strings.Repeat("cd", 20),
		Sig:   make([]byte, ed25519.SignatureSize-1),
	}); err == nil {
		t.Fatal("expected short sig row to be skipped")
	}
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func internalDeadServer(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func validServeConfig(t *testing.T) *config.Config {
	t.Helper()
	cfg := &config.Config{}
	cfg.Schedule.Interval = config.Duration(30 * time.Millisecond)
	cfg.Log.Level = "error"
	cfg.Downloaders = []config.DownloaderConfig{{Type: "qbittorrent", URL: internalDeadServer(t)}}
	return cfg
}

func TestRunServeStopsOnContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cfg := validServeConfig(t)
	st, err := store.Open(filepath.Join(t.TempDir(), "sp.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	app := NewAppWithComponents(cfg, "", discardLogger(), st, nil, io.Discard)
	var passes atomic.Int32
	go func() {
		for passes.Load() == 0 {
			time.Sleep(2 * time.Millisecond)
		}
		cancel()
	}()
	err = runServe(ctx, app, 30*time.Millisecond, discardLogger(), func(c context.Context) { passes.Add(1); _ = c })
	if err != nil {
		t.Fatal(err)
	}
	if passes.Load() < 1 {
		t.Fatal("no pass executed")
	}
}
