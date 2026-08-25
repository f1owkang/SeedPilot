package cli_test

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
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
	"time"

	"github.com/seedpilot/seedpilot/internal/cli"
	"github.com/seedpilot/seedpilot/internal/config"
	"github.com/seedpilot/seedpilot/internal/net"
	"github.com/seedpilot/seedpilot/internal/reseed"
	"github.com/seedpilot/seedpilot/internal/sitesearch"
	"github.com/seedpilot/seedpilot/internal/store"
	"github.com/seedpilot/seedpilot/internal/torrentfile"
)

func TestVersionCommandPrintsVersion(t *testing.T) {
	var out bytes.Buffer
	root := cli.NewRootCmd()
	root.SetOut(&out)
	root.SetArgs([]string{"version"})
	if err := root.Execute(); err != nil {
		t.Fatalf("execute version: %v", err)
	}
	if !strings.Contains(out.String(), "seedpilot dev") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}

func TestVersionOutputContainsCommit(t *testing.T) {
	var out bytes.Buffer
	root := cli.NewRootCmd()
	root.SetOut(&out)
	root.SetArgs([]string{"version"})
	if err := root.Execute(); err != nil {
		t.Fatalf("execute version: %v", err)
	}
	if !strings.Contains(out.String(), "(none)") {
		t.Fatalf("commit missing in output: %q", out.String())
	}
}

func deadDownloaderServer(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func writeTempConfig(t *testing.T, dir string) string {
	t.Helper()
	content := "node:\n  name: cli-test\n  identity_file: " + filepath.ToSlash(filepath.Join(dir, "test.key")) +
		"\nschedule:\n  interval: 1h\ndownloaders:\n  - type: qbittorrent\n    url: " + deadDownloaderServer(t) + "\n"
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestConfigValidateOk(t *testing.T) {
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	root := cli.NewRootCmd()
	root.SetOut(&out)
	root.SetErr(&errOut)
	root.SetArgs([]string{"--config", writeTempConfig(t, dir), "config", "validate"})
	if err := root.Execute(); err != nil {
		t.Fatalf("validate failed: %v (%s)", err, errOut.String())
	}
	if !strings.Contains(out.String(), "config ok") {
		t.Fatalf("output = %q", out.String())
	}
}

func TestConfigValidateFailureExitsWithError(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.yaml")
	os.WriteFile(bad, []byte("downloaders:\n  - type: nope\n    url: x\n"), 0o600)
	root := cli.NewRootCmd()
	root.SetArgs([]string{"--config", bad, "config", "validate"})
	if err := root.Execute(); err == nil {
		t.Fatal("expected error")
	}
}

func TestRunReportsPipelineSummary(t *testing.T) {
	t.Setenv("SEEDPILOT_DB", filepath.Join(t.TempDir(), "sp.db"))
	dir := t.TempDir()
	var out bytes.Buffer
	root := cli.NewRootCmd()
	root.SetOut(&out)
	root.SetArgs([]string{"--config", writeTempConfig(t, dir), "run"})
	if err := root.Execute(); err != nil {
		t.Fatalf("run: %v", err)
	}
	s := out.String()
	if !strings.Contains(s, "downloaders=1") || !strings.Contains(s, "pushed=0") {
		t.Fatalf("summary incomplete: %q", s)
	}
	if !strings.Contains(s, "net_new=0") || !strings.Contains(s, "net_total=0") {
		t.Fatalf("summary missing network counters: %q", s)
	}
}

func TestRunSummarizesCountsAcrossDownloaders(t *testing.T) {
	t.Setenv("SEEDPILOT_DB", filepath.Join(t.TempDir(), "sp.db"))
	dir := t.TempDir()
	urlA := deadDownloaderServer(t)
	urlB := deadDownloaderServer(t)
	content := "node:\n  identity_file: " + filepath.ToSlash(filepath.Join(dir, "test.key")) +
		"\nschedule:\n  interval: 1h\ndownloaders:\n  - type: qbittorrent\n    url: " + urlA +
		"\n  - type: transmission\n    url: " + urlB + "\n"
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	root := cli.NewRootCmd()
	root.SetOut(&out)
	root.SetArgs([]string{"--config", path, "run"})
	if err := root.Execute(); err != nil {
		t.Fatalf("run: %v", err)
	}
	s := out.String()
	if !strings.Contains(s, "downloaders=2") || !strings.Contains(s, "failed=2") {
		t.Fatalf("summary incomplete: %q", s)
	}
	if !strings.Contains(s, "net_new=0") || !strings.Contains(s, "net_total=0") {
		t.Fatalf("summary missing network counters: %q", s)
	}
}

func TestRunNoNetworkSkipsIdentityCreation(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "c.yaml")
	identity := filepath.Join(dir, "id.key")
	content := "network:\n  enabled: true\nnode:\n  identity_file: " + filepath.ToSlash(identity) +
		"\ndownloaders:\n  - type: qbittorrent\n    url: " + deadDownloaderServer(t) + "\n"
	if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SEEDPILOT_DB", filepath.Join(dir, "sp.db"))
	var out bytes.Buffer
	root := cli.NewRootCmd()
	root.SetOut(&out)
	root.SetArgs([]string{"--config", cfgPath, "run", "--no-network"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(identity); !os.IsNotExist(err) {
		t.Fatalf("identity should not exist for --no-network, got %v", err)
	}
}

func TestServeRunsPipelineOnce(t *testing.T) {
	t.Setenv("SEEDPILOT_DB", filepath.Join(t.TempDir(), "sp.db"))
	dir := t.TempDir()
	var out bytes.Buffer
	root := cli.NewRootCmd()
	root.SetOut(&out)
	root.SetArgs([]string{"--config", writeTempConfig(t, dir), "serve"})
	if err := root.Execute(); err != nil {
		t.Fatalf("serve: %v", err)
	}
	s := out.String()
	if !strings.Contains(s, "downloaders=1") || !strings.Contains(s, "pushed=0") {
		t.Fatalf("serve did not run pipeline: %q", s)
	}
	if !strings.Contains(s, "net_new=0") || !strings.Contains(s, "net_total=0") {
		t.Fatalf("summary missing network counters: %q", s)
	}
}

type fakeMatcher struct {
	calls int
	got   [][]byte
	recs  []net.Record
	err   error
}

func (f *fakeMatcher) Name() string { return "fake" }

func (f *fakeMatcher) Match(ctx context.Context, hashes [][]byte) ([]net.Record, error) {
	f.calls++
	f.got = hashes
	return f.recs, f.err
}

func multiTorrentServer(t *testing.T, hashes []string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v2/auth/login":
			http.SetCookie(w, &http.Cookie{Name: "SID", Value: "test-sid"})
			_, _ = w.Write([]byte("Ok."))
		case "/api/v2/torrents/info":
			var rows []string
			for i, h := range hashes {
				rows = append(rows, fmt.Sprintf(`{"hash":%q,"name":"t%d","size":1234,"state":"uploading"}`, h, i))
			}
			fmt.Fprintf(w, "[%s]", strings.Join(rows, ","))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func liveDownloaderServer(t *testing.T, hashHex string) string {
	t.Helper()
	return multiTorrentServer(t, []string{hashHex})
}

func newTestApp(t *testing.T, cfg *config.Config, m cli.Matcher) (*cli.App, *bytes.Buffer) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "sp.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	out := &bytes.Buffer{}
	app := cli.NewAppWithComponents(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), st, m, out)
	return app, out
}

func newTestAppWithLogs(t *testing.T, cfg *config.Config, m cli.Matcher, logs io.Writer) (*cli.App, *bytes.Buffer) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "sp.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	out := &bytes.Buffer{}
	app := cli.NewAppWithComponents(cfg, slog.New(slog.NewTextHandler(logs, nil)), st, m, out)
	return app, out
}

func TestRunNetworkPhaseIntegration(t *testing.T) {
	cfg := &config.Config{}
	cfg.Schedule.Interval = config.Duration(time.Hour)
	cfg.Log.Level = "error"
	cfg.Downloaders = []config.DownloaderConfig{{Type: "qbittorrent", URL: liveDownloaderServer(t, strings.Repeat("ab", 32))}}
	fake := &fakeMatcher{}
	app, out := newTestApp(t, cfg, fake)
	ctx := context.Background()
	if err := app.RunOnce(ctx, false); err != nil {
		t.Fatal(err)
	}
	if fake.calls != 1 {
		t.Fatalf("matcher calls = %d, want 1 (hashes must be collected from live downloader)", fake.calls)
	}
	if err := app.RunOnce(ctx, true); err != nil {
		t.Fatal(err)
	}
	if fake.calls != 1 {
		t.Fatalf("--no-network must skip matcher, calls = %d, want 1", fake.calls)
	}
	if !strings.Contains(out.String(), "net_new=0") {
		t.Fatalf("summary missing net_new=0: %q", out.String())
	}
}

func TestRunCollectsBitTorrentV1InfoHash(t *testing.T) {
	cfg := &config.Config{}
	cfg.Schedule.Interval = config.Duration(time.Hour)
	cfg.Log.Level = "error"
	v1Hex := strings.Repeat("ab", 20)
	cfg.Downloaders = []config.DownloaderConfig{{Type: "qbittorrent", URL: liveDownloaderServer(t, v1Hex)}}
	fake := &fakeMatcher{}
	app, _ := newTestApp(t, cfg, fake)
	if err := app.RunOnce(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	if fake.calls != 1 {
		t.Fatalf("matcher calls = %d, want 1 for 40-hex v1 info hash", fake.calls)
	}
	want, _ := hex.DecodeString(v1Hex)
	if len(fake.got) != 1 || !bytes.Equal(fake.got[0], want) {
		t.Fatalf("matcher received unexpected hashes: %v", fake.got)
	}
}

func TestRunWarnsAndSkipsUnusableInfoHashes(t *testing.T) {
	cfg := &config.Config{}
	cfg.Schedule.Interval = config.Duration(time.Hour)
	cfg.Log.Level = "warn"
	shortHex := strings.Repeat("cd", 19)
	cfg.Downloaders = []config.DownloaderConfig{{Type: "qbittorrent", URL: multiTorrentServer(t, []string{shortHex, "zznothex"})}}
	fake := &fakeMatcher{}
	logs := &bytes.Buffer{}
	app, _ := newTestAppWithLogs(t, cfg, fake, logs)
	if err := app.RunOnce(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	if fake.calls != 0 {
		t.Fatalf("matcher calls = %d, want 0 (all hashes unusable)", fake.calls)
	}
	logged := logs.String()
	if !strings.Contains(logged, "level=WARN") {
		t.Fatalf("no warn entries logged: %q", logged)
	}
	if !strings.Contains(logged, shortHex) || !strings.Contains(logged, "zznothex") {
		t.Fatalf("offending hashes missing from warn log: %q", logged)
	}
}

func TestRunSkipsMatcherWhenNoHashesCollected(t *testing.T) {
	cfg := &config.Config{}
	cfg.Schedule.Interval = config.Duration(time.Hour)
	cfg.Log.Level = "error"
	cfg.Downloaders = []config.DownloaderConfig{{Type: "qbittorrent", URL: deadDownloaderServer(t)}}
	fake := &fakeMatcher{}
	app, out := newTestApp(t, cfg, fake)
	if err := app.RunOnce(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	if fake.calls != 0 {
		t.Fatalf("matcher must not run without local hashes, calls = %d", fake.calls)
	}
	if !strings.Contains(out.String(), "net_new=0 net_total=0") {
		t.Fatalf("unexpected summary: %q", out.String())
	}
}

func TestRunUpsertsMatchedRecordsAndCountsNetNew(t *testing.T) {
	cfg := &config.Config{}
	cfg.Schedule.Interval = config.Duration(time.Hour)
	cfg.Log.Level = "error"
	cfg.Downloaders = []config.DownloaderConfig{{Type: "qbittorrent", URL: liveDownloaderServer(t, strings.Repeat("ab", 32))}}
	hashA := bytes.Repeat([]byte{0xab}, 32)
	hashB := bytes.Repeat([]byte{0xcd}, 32)
	fake := &fakeMatcher{recs: []net.Record{{HashA: hashA, HashB: hashB, Size: 5, Title: "matched-title"}}}
	app, out := newTestApp(t, cfg, fake)
	ctx := context.Background()
	if err := app.RunOnce(ctx, false); err != nil {
		t.Fatal(err)
	}
	total, err := app.Store().CountMappings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 {
		t.Fatalf("mapping count = %d, want 1", total)
	}
	first := out.String()
	if !strings.Contains(first, "net_new=1 net_total=1") {
		t.Fatalf("first run summary = %q", first)
	}
	if err := app.RunOnce(ctx, false); err != nil {
		t.Fatal(err)
	}
	second := out.String()
	if !strings.Contains(second[len(first):], "net_new=0 net_total=1") {
		t.Fatalf("second run summary = %q", second)
	}
}

func TestRunMatcherErrorIsWarnOnly(t *testing.T) {
	cfg := &config.Config{}
	cfg.Schedule.Interval = config.Duration(time.Hour)
	cfg.Log.Level = "error"
	cfg.Downloaders = []config.DownloaderConfig{{Type: "qbittorrent", URL: liveDownloaderServer(t, strings.Repeat("ab", 32))}}
	fake := &fakeMatcher{err: fmt.Errorf("psi exploded")}
	app, out := newTestApp(t, cfg, fake)
	if err := app.RunOnce(context.Background(), false); err != nil {
		t.Fatalf("matcher failure must not abort pipeline: %v", err)
	}
	if !strings.Contains(out.String(), "net_new=0 net_total=0") {
		t.Fatalf("unexpected summary: %q", out.String())
	}
}

func buildRawTorrentForCLI(name string, length int64) []byte {
	info := "d6:lengthi" + strconv.FormatInt(length, 10) + "e4:name" + strconv.Itoa(len(name)) + ":" + name + "e"
	return []byte("d8:announce3:foo4:info" + info + "e")
}

func cliRecordFrom(raw []byte) net.Record {
	tor, err := torrentfile.Parse(raw)
	if err != nil {
		panic(err)
	}
	return net.Record{
		HashA: append([]byte(nil), tor.InfoHash[:]...),
		HashB: []byte("bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"),
		Size:  uint64(tor.TotalSize),
		Title: tor.Name,
	}
}

func quietCLILogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func fakeNexusSite(t *testing.T, raw []byte, title string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/tor":
			fmt.Fprintf(w, "<table><tr><td><a href=\"details.php?id=9\" title=\"row\">%s</a></td><td align=\"center\">777B</td></tr></table>", title)
		case "/dl":
			_, _ = w.Write(raw)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

type fakeQBit struct {
	srv  *httptest.Server
	mu   sync.Mutex
	adds [][]byte
}

func workingFakeQbit(t *testing.T) *fakeQBit {
	t.Helper()
	f := &fakeQBit{}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v2/auth/login", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "SID", Value: "e2e-sid"})
		_, _ = w.Write([]byte("Ok."))
	})
	mux.HandleFunc("/api/v2/torrents/info", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("[]"))
	})
	mux.HandleFunc("/api/v2/torrents/add", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseMultipartForm(1 << 20)
		file, _, err := r.FormFile("torrents")
		if err == nil {
			data, rerr := io.ReadAll(file)
			_ = file.Close()
			if rerr == nil {
				f.mu.Lock()
				f.adds = append(f.adds, data)
				f.mu.Unlock()
			}
		}
		_, _ = w.Write([]byte("Ok."))
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeQBit) addedTorrents() [][]byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([][]byte(nil), f.adds...)
}

const e2eCookieEnv = "SEEDPILOT_E2E_SITE_COOKIE"

func minimalEnabledConfig(qbURL, siteURL string) *config.Config {
	cfg := &config.Config{}
	cfg.Schedule.Interval = config.Duration(time.Hour)
	cfg.Log.Level = "error"
	cfg.Network.Enabled = true
	cfg.Downloaders = []config.DownloaderConfig{{Type: "qbittorrent", URL: qbURL}}
	cfg.Sites = []config.SiteConfig{{
		Name:         "e2e-site",
		BaseURL:      siteURL,
		Cookie:       config.SecretRef(e2eCookieEnv),
		SearchPath:   "/tor?s={title}",
		DownloadPath: "/dl?id={id}",
	}}
	return cfg
}

func cliSitesFromConfigs(t *testing.T, cfg *config.Config) []sitesearch.Searcher {
	t.Helper()
	t.Setenv(e2eCookieEnv, "uid=1; pass=e2e")
	sites := make([]sitesearch.Searcher, 0, len(cfg.Sites))
	for _, sc := range cfg.Sites {
		s, err := sitesearch.NewSearcher(sc, nil)
		if err != nil {
			t.Fatal(err)
		}
		sites = append(sites, s)
	}
	return sites
}

func TestRunEndToEndAcquiresMatchedRecord(t *testing.T) {
	raw := buildRawTorrentForCLI("E2E.Acquired", 777)
	rec := cliRecordFrom(raw)

	qb := workingFakeQbit(t)
	siteURL := fakeNexusSite(t, raw, rec.Title)
	cfg := minimalEnabledConfig(qb.srv.URL, siteURL)
	st, err := store.Open(filepath.Join(t.TempDir(), "sp.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	fake := &fakeMatcher{recs: []net.Record{rec}}
	out := &bytes.Buffer{}
	app := cli.NewAppWithComponents(cfg, quietCLILogger(), st, fake, out)
	app.SetAcquirer(reseed.NewAcquirer(cliSitesFromConfigs(t, cfg), quietCLILogger()))

	if err := app.RunOnce(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	if !strings.Contains(s, "acquired=1") {
		t.Fatalf("summary = %q", s)
	}
	if fake.calls != 1 {
		t.Fatalf("matcher must be called once, calls = %d", fake.calls)
	}
	found := false
	for _, got := range qb.addedTorrents() {
		if bytes.Equal(got, raw) {
			found = true
		}
	}
	if !found {
		t.Fatalf("fake qB did not receive torrent bytes, adds = %d", len(qb.addedTorrents()))
	}
}
