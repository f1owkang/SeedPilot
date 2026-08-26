package cli

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/seedpilot/seedpilot/internal/config"
	"github.com/seedpilot/seedpilot/internal/store"
	"github.com/seedpilot/seedpilot/internal/web"
)

func wizardDeadServer(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.NewServeMux())
	u := srv.URL
	srv.Close()
	return u
}

func wizardFakeQB(t *testing.T, torrents []map[string]any, seenPass *atomic.Value) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v2/auth/login", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil || r.Form.Get("username") == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if seenPass != nil {
			seenPass.Store(r.Form.Get("password"))
		}
		http.SetCookie(w, &http.Cookie{Name: "SID", Value: "wiz"})
		_, _ = w.Write([]byte("Ok."))
	})
	mux.HandleFunc("/api/v2/torrents/info", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") == "" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		_ = json.NewEncoder(w).Encode(torrents)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

const wizSiteHTML = `<table>
<tr><td><a href="details.php?id=101">Ubuntu.24.04.ISO</a></td><td>1.46GB</td></tr>
<tr><td><a href="details.php?id=102">Debian.12.Netinst</a></td><td>768.5MB</td></tr>
</table>`

func wizardFakeSite(t *testing.T, wantCookie string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/torrents.php", func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.RawQuery, "search=") {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if r.Header.Get("Cookie") != wantCookie {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		_, _ = w.Write([]byte(wizSiteHTML))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestAppTestDownloaderAgainstFakeQB(t *testing.T) {
	app, _ := newWebTestApp(t)
	var seenPass atomic.Value
	srv := wizardFakeQB(t, []map[string]any{
		{"hash": "aaa", "name": "A", "size": 111, "state": "stalledUP"},
	}, &seenPass)
	res := app.TestDownloader(context.Background(), web.DownloaderTest{
		Type: "qbittorrent", URL: srv.URL, Username: "admin", Password: "s3cret",
	})
	if !res.OK || res.Count != 1 || res.Detail != "" {
		t.Fatalf("res=%+v", res)
	}
	if seenPass.Load().(string) != "s3cret" {
		t.Fatalf("form password not forwarded, got %q", seenPass.Load())
	}
}

func TestAppTestDownloaderUnreachable(t *testing.T) {
	app, _ := newWebTestApp(t)
	res := app.TestDownloader(context.Background(), web.DownloaderTest{
		Type: "qbittorrent", URL: wizardDeadServer(t),
	})
	if res.OK || res.Detail == "" {
		t.Fatalf("res=%+v", res)
	}
}

func TestAppTestDownloaderRejectsBadType(t *testing.T) {
	app, _ := newWebTestApp(t)
	res := app.TestDownloader(context.Background(), web.DownloaderTest{Type: "aria3", URL: "http://127.0.0.1:1"})
	if res.OK || res.Detail == "" {
		t.Fatalf("res=%+v", res)
	}
}

func TestAppTestSiteWithFormCookie(t *testing.T) {
	app, _ := newWebTestApp(t)
	srv := wizardFakeSite(t, "uid=7; pass=zz")
	res := app.TestSite(context.Background(), web.SiteTest{
		Name: "demo", BaseURL: srv.URL, Cookie: "uid=7; pass=zz",
		SearchPath: "/torrents.php?search={title}", DownloadPath: "/download.php?id={id}",
	})
	if !res.OK || res.Count != 2 || res.Detail != "" {
		t.Fatalf("res=%+v", res)
	}
}

func TestAppTestSiteRejectsBadCookie(t *testing.T) {
	app, _ := newWebTestApp(t)
	srv := wizardFakeSite(t, "uid=7; pass=zz")
	res := app.TestSite(context.Background(), web.SiteTest{
		Name: "demo", BaseURL: srv.URL, Cookie: "wrong=cookie",
		SearchPath: "/torrents.php?search={title}", DownloadPath: "/download.php?id={id}",
	})
	if res.OK || res.Detail == "" {
		t.Fatalf("res=%+v", res)
	}
}

func wizardTestConfig(path string) (*config.Config, error) {
	cfg := &config.Config{}
	cfg.Schedule.Interval = config.Duration(time.Hour)
	cfg.Log.Level = "error"
	cfg.Downloaders = []config.DownloaderConfig{{Type: "qbittorrent", URL: "http://127.0.0.1:8080"}}
	if err := config.Save(path, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func newWizardApp(t *testing.T) (*App, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	base, err := wizardTestConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(filepath.Join(dir, "sp.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return NewAppWithComponents(base, path, discardLogger(), st, nil, nil), path
}

func TestApplyWizardFailureLeavesMemoryClean(t *testing.T) {
	app, path := newWizardApp(t)
	bad := web.WizardPayload{Downloader: web.DownloaderTest{Type: "nope"}, IntervalMinutes: 60}
	if err := app.ApplyWizard(bad); err == nil {
		t.Fatal("expected validate failure")
	}
	if got := app.Cfg().Downloaders[0].Type; got != "qbittorrent" {
		t.Fatalf("in-memory cfg poisoned: %q", got)
	}
	after, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if after.Downloaders[0].Type != "qbittorrent" {
		t.Fatalf("disk cfg diverged: %q", after.Downloaders[0].Type)
	}
}

func TestCfgSwapRaceSmoke(t *testing.T) {
	app, _ := newWizardApp(t)
	var wg sync.WaitGroup
	stop := make(chan struct{})
	wg.Add(2)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
				cfg := app.Cfg()
				if len(cfg.Downloaders) > 0 && cfg.Downloaders[0].Type == "" {
					t.Error("observed torn config state")
					return
				}
				_ = app.Snapshot()
			}
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 200; i++ {
			_ = app.ApplyWizard(web.WizardPayload{
				Downloader:      web.DownloaderTest{Type: "qbittorrent", URL: "http://x"},
				IntervalMinutes: 60,
			})
		}
	}()
	close(stop)
	wg.Wait()
}

func TestApplyWizardPersistsPlainSecretsAndHotReloads(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	base, err := wizardTestConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(filepath.Join(dir, "sp.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	app := NewAppWithComponents(base, path, discardLogger(), st, nil, nil)

	err = app.ApplyWizard(web.WizardPayload{
		Downloader: web.DownloaderTest{Type: "transmission", URL: "http://127.0.0.1:9091", Username: "admin", Password: "pw-secret"},
		Sites: []web.SiteTest{{
			Name: "ptdemo", BaseURL: "https://pt.example.com", Cookie: "uid=1; pass=k",
			SearchPath: "/torrents.php?search={title}", DownloadPath: "/download.php?id={id}",
		}},
		IntervalMinutes: 30,
		DataRoot:        dir,
	})
	if err != nil {
		t.Fatal(err)
	}

	loaded, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Downloaders) != 1 {
		t.Fatalf("downloaders=%+v", loaded.Downloaders)
	}
	d := loaded.Downloaders[0]
	if d.Type != "transmission" || d.URL != "http://127.0.0.1:9091" || d.Username != "admin" {
		t.Fatalf("downloader=%+v", d)
	}
	if d.PlainPassword != "pw-secret" || d.Password != "" {
		t.Fatalf("password fields=%+v", d)
	}
	if len(loaded.Sites) != 1 {
		t.Fatalf("sites=%+v", loaded.Sites)
	}
	s := loaded.Sites[0]
	if s.Name != "ptdemo" || s.BaseURL != "https://pt.example.com" {
		t.Fatalf("site fields=%+v", s)
	}
	if s.PlainCookie != "uid=1; pass=k" || s.Cookie != "" {
		t.Fatalf("cookie fields=%+v", s)
	}
	if s.SearchPath != "/torrents.php?search={title}" || s.DownloadPath != "/download.php?id={id}" {
		t.Fatalf("site paths=%+v", s)
	}
	if loaded.Schedule.Interval != config.Duration(30*time.Minute) {
		t.Fatalf("interval=%s", time.Duration(loaded.Schedule.Interval))
	}
	if loaded.Library.DataRoot != dir {
		t.Fatalf("data root=%q", loaded.Library.DataRoot)
	}
	if err := loaded.Validate(); err != nil {
		t.Fatal(err)
	}
	if app.acquirer == nil {
		t.Fatal("acquirer not rebuilt after apply")
	}
}

func TestApplyWizardRejectsInvalidPayloadKeepsFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	base, err := wizardTestConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(filepath.Join(dir, "sp.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	app := NewAppWithComponents(base, path, discardLogger(), st, nil, nil)

	err = app.ApplyWizard(web.WizardPayload{
		Downloader:      web.DownloaderTest{Type: "aria3", URL: "::bad::"},
		IntervalMinutes: 30,
	})
	if err == nil {
		t.Fatal("expected validation error")
	}
	after, lerr := config.Load(path)
	if lerr != nil {
		t.Fatal(lerr)
	}
	if after.Downloaders[0].Type != "qbittorrent" {
		t.Fatalf("config file mutated despite validation failure: %+v", after.Downloaders[0])
	}
}
