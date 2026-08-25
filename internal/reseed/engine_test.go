package reseed_test

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/seedpilot/seedpilot/internal/config"
	"github.com/seedpilot/seedpilot/internal/downloader"
	"github.com/seedpilot/seedpilot/internal/reseed"
	"github.com/seedpilot/seedpilot/internal/torrentfile"
)

type stubClient struct {
	existing []downloader.Torrent
	added    [][]byte
	addErr   error
	mu       sync.Mutex
}

func (s *stubClient) ListTorrents(ctx context.Context) ([]downloader.Torrent, error) {
	return s.existing, nil
}

func (s *stubClient) AddTorrent(ctx context.Context, data []byte, savePath string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.addErr != nil {
		return s.addErr
	}
	s.added = append(s.added, data)
	return nil
}

func (s *stubClient) TorrentState(ctx context.Context, hash string) (downloader.State, error) {
	return downloader.StateUnknown, nil
}

func writeTorrent(t *testing.T, dir, fname, innerName string, length int64) string {
	t.Helper()
	info := "d6:lengthi" + strconv.FormatInt(length, 10) + "e4:name" + strconv.Itoa(len(innerName)) + ":" + innerName + "e"
	raw := "d8:announce3:foo4:info" + info + "e"
	path := filepath.Join(dir, fname)
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func newEngine(t *testing.T, dl downloader.Client, dirs []string, dataRoot string) *reseed.Engine {
	return reseed.New(dl, dirs, dataRoot, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func hashesOf(t *testing.T, raws []string) []downloader.Torrent {
	t.Helper()
	var out []downloader.Torrent
	for _, r := range raws {
		tor, err := torrentfile.Parse(mustBytes(r))
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, downloader.Torrent{InfoHash: hexEncode(tor.InfoHash[:]), Name: tor.Name})
	}
	return out
}

func hexEncode(b []byte) string { return hex.EncodeToString(b) }

func mustBytes(s string) []byte { return []byte(s) }

func TestEngineSkipsExistingAndPushesNew(t *testing.T) {
	dir := t.TempDir()
	pNew := writeTorrent(t, dir, "new.torrent", "Brand-New", 10)
	pDup := writeTorrent(t, dir, "dup.torrent", "Already-There", 20)
	dupRaw, _ := os.ReadFile(pDup)

	stub := &stubClient{existing: hashesOf(t, []string{string(dupRaw)})}
	engine := newEngine(t, stub, []string{dir}, "")

	results, err := engine.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("results = %+v", results)
	}
	r := results[0]
	if r.Path != pNew || r.Status != "pushed" || r.Name != "Brand-New" {
		t.Fatalf("r = %+v", r)
	}
	if len(stub.added) != 1 {
		t.Fatalf("added = %d", len(stub.added))
	}
}

func TestEngineValidatesDataDir(t *testing.T) {
	dir := t.TempDir()
	writeTorrent(t, dir, "a.torrent", "Needs-Data", 5)
	dataRoot := t.TempDir()
	stub := &stubClient{}
	engine := newEngine(t, stub, []string{dir}, dataRoot)
	results, err := engine.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Status != "skipped" || !strings.Contains(results[0].Message, "data directory missing") {
		t.Fatalf("results = %+v", results)
	}
	if len(stub.added) != 0 {
		t.Fatal("must not push when data missing")
	}
}

func TestEnginePushesWhenDataPresent(t *testing.T) {
	dir := t.TempDir()
	writeTorrent(t, dir, "a.torrent", "Has-Data", 5)
	dataRoot := t.TempDir()
	if err := os.Mkdir(filepath.Join(dataRoot, "Has-Data"), 0o755); err != nil {
		t.Fatal(err)
	}
	stub := &stubClient{}
	results, err := newEngine(t, stub, []string{dir}, dataRoot).Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Status != "pushed" {
		t.Fatalf("results = %+v", results)
	}
}

func TestEngineCorruptTorrentIsFailed(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "broken.torrent")
	if err := os.WriteFile(bad, []byte("garbage"), 0o600); err != nil {
		t.Fatal(err)
	}
	results, err := newEngine(t, &stubClient{}, []string{dir}, "").Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Status != "failed" || !strings.Contains(results[0].Message, bad) {
		t.Fatalf("results = %+v", results)
	}
}

func TestEngineAddFailureIsFailed(t *testing.T) {
	dir := t.TempDir()
	writeTorrent(t, dir, "a.torrent", "Will-Fail", 5)
	stub := &stubClient{addErr: context.DeadlineExceeded}
	results, err := newEngine(t, stub, []string{dir}, "").Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Status != "failed" {
		t.Fatalf("results = %+v", results)
	}
}

func TestEngineContinuesPastUnreadableSubdir(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "locked")
	if err := os.Mkdir(bad, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(bad, 0o755) })
	if err := os.Chmod(bad, 0o000); err != nil {
		t.Skip("cannot chmod on this filesystem")
	}
	if f, err := os.Open(bad); err == nil {
		_, rdErr := f.ReadDir(-1)
		_ = f.Close()
		if rdErr == nil {
			t.Skip("chmod does not restrict directory reads on this filesystem")
		}
	}
	writeTorrent(t, dir, "ok.torrent", "Survivor", 5)
	results, err := newEngine(t, &stubClient{}, []string{dir}, "").Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range results {
		if r.Name == "Survivor" && r.Status == "pushed" {
			found = true
		}
	}
	if !found {
		t.Fatalf("survivor torrent not backfilled: %+v", results)
	}
}

func TestEngineDedupesIdenticalInfoHashWithinRun(t *testing.T) {
	dir := t.TempDir()
	p := writeTorrent(t, dir, "a.torrent", "Same-Torrent", 7)
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.torrent"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	stub := &stubClient{}
	results, err := newEngine(t, stub, []string{dir}, "").Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Status != "pushed" || results[0].Path != p {
		t.Fatalf("results = %+v", results)
	}
	if len(stub.added) != 1 {
		t.Fatalf("added = %d", len(stub.added))
	}
}

func TestEngineRejectsUnsafeNames(t *testing.T) {
	dir := t.TempDir()
	info := "d6:lengthi1e4:name7:../../xe"
	raw := "d8:announce3:foo4:info" + info + "e"
	path := filepath.Join(dir, "evil.torrent")
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	results, err := newEngine(t, &stubClient{}, []string{dir}, t.TempDir()).Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Status != "skipped" || !strings.Contains(results[0].Message, "unsafe torrent name") {
		t.Fatalf("results = %+v", results)
	}
}

func TestEngineEndToEndWithFakeQbit(t *testing.T) {
	var added [][]byte
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v2/auth/login", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "SID", Value: "s"})
		_, _ = w.Write([]byte("Ok."))
	})
	mux.HandleFunc("/api/v2/torrents/info", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]any{})
	})
	mux.HandleFunc("/api/v2/torrents/add", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseMultipartForm(1 << 20)
		file, _, err := r.FormFile("torrents")
		if err != nil {
			t.Errorf("form file: %v", err)
			return
		}
		defer file.Close()
		buf := &bytes.Buffer{}
		if _, err := io.Copy(buf, file); err != nil {
			t.Errorf("copy: %v", err)
		}
		added = append(added, buf.Bytes())
		_, _ = w.Write([]byte("Ok."))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c, err := downloader.New(config.DownloaderConfig{Type: "qbittorrent", URL: srv.URL, Username: "u"})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	writeTorrent(t, dir, "e2e.torrent", "E2E-Win", 42)
	results, err := newEngine(t, c, []string{dir}, "").Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Status != "pushed" {
		t.Fatalf("results = %+v", results)
	}
	if len(added) != 1 || !bytes.Contains(added[0], []byte("E2E-Win")) {
		t.Fatalf("pushed payload mismatch: %d", len(added))
	}
}
