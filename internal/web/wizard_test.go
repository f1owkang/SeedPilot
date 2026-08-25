package web_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/seedpilot/seedpilot/internal/web"
)

func (f *fakeBackend) TestDownloader(_ context.Context, d web.DownloaderTest) web.TestResult {
	f.dlProbes = append(f.dlProbes, d)
	return f.dlResult
}

func (f *fakeBackend) TestSite(_ context.Context, s web.SiteTest) web.TestResult {
	f.siteProbes = append(f.siteProbes, s)
	return f.siteResult
}

func (f *fakeBackend) ApplyWizard(w web.WizardPayload) error {
	f.applies = append(f.applies, w)
	return f.applyErr
}

func postJSON(t *testing.T, h http.Handler, path, token, body string) (*http.Response, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("X-SeedPilot-Token", token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	res := w.Result()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res, out
}

func TestWizardRoutesRequireAuth(t *testing.T) {
	h := testServer(&fakeBackend{})
	for _, path := range []string{"/api/wizard/test-downloader", "/api/wizard/test-site", "/api/wizard/complete"} {
		res, _ := postJSON(t, h, path, "", "{}")
		if res.StatusCode != http.StatusUnauthorized {
			t.Fatalf("%s: status %d", path, res.StatusCode)
		}
	}
}

func TestWizardTestDownloaderRouteShape(t *testing.T) {
	b := &fakeBackend{dlResult: web.TestResult{OK: true, Count: 3}}
	h := testServer(b)
	body := `{"type":"qbittorrent","url":"http://q:8080","username":"admin","password":"pw"}`
	res, out := postJSON(t, h, "/api/wizard/test-downloader", testToken, body)
	if res.StatusCode != 200 {
		t.Fatalf("status=%d", res.StatusCode)
	}
	want := web.DownloaderTest{Type: "qbittorrent", URL: "http://q:8080", Username: "admin", Password: "pw"}
	if len(b.dlProbes) != 1 || b.dlProbes[0] != want {
		t.Fatalf("recorded=%+v", b.dlProbes)
	}
	if out["ok"] != true || out["count"].(float64) != 3 || out["detail"] != "" {
		t.Fatalf("body=%v", out)
	}
}

func TestWizardTestSiteRouteShape(t *testing.T) {
	b := &fakeBackend{siteResult: web.TestResult{OK: true, Count: 5}}
	h := testServer(b)
	body := `{"name":"pt","base_url":"https://pt.example","cookie":"uid=1","search_path":"/s?search={title}","download_path":"/d?id={id}"}`
	res, out := postJSON(t, h, "/api/wizard/test-site", testToken, body)
	if res.StatusCode != 200 {
		t.Fatalf("status=%d", res.StatusCode)
	}
	want := web.SiteTest{Name: "pt", BaseURL: "https://pt.example", Cookie: "uid=1", SearchPath: "/s?search={title}", DownloadPath: "/d?id={id}"}
	if len(b.siteProbes) != 1 || b.siteProbes[0] != want {
		t.Fatalf("recorded=%+v", b.siteProbes)
	}
	if out["ok"] != true || out["count"].(float64) != 5 || out["detail"] != "" {
		t.Fatalf("body=%v", out)
	}
}

func TestWizardCompleteRouteApplies(t *testing.T) {
	b := &fakeBackend{}
	h := testServer(b)
	body := `{"downloader":{"type":"qbittorrent","url":"http://q:8080","username":"admin","password":"pw"},"sites":[{"name":"pt","base_url":"https://pt.example","cookie":"c","search_path":"/s?search={title}","download_path":"/d?id={id}"}],"interval_minutes":45,"data_root":"/data"}`
	res, out := postJSON(t, h, "/api/wizard/complete", testToken, body)
	if res.StatusCode != 200 || out["ok"] != true {
		t.Fatalf("status=%d body=%v", res.StatusCode, out)
	}
	want := web.WizardPayload{
		Downloader: web.DownloaderTest{Type: "qbittorrent", URL: "http://q:8080", Username: "admin", Password: "pw"},
		Sites: []web.SiteTest{{
			Name: "pt", BaseURL: "https://pt.example", Cookie: "c",
			SearchPath: "/s?search={title}", DownloadPath: "/d?id={id}",
		}},
		IntervalMinutes: 45,
		DataRoot:        "/data",
	}
	if len(b.applies) != 1 || !reflect.DeepEqual(b.applies[0], want) {
		t.Fatalf("applied=%+v", b.applies)
	}
}

func TestWizardCompleteRouteReportsError(t *testing.T) {
	b := &fakeBackend{applyErr: errors.New("bad config")}
	h := testServer(b)
	res, out := postJSON(t, h, "/api/wizard/complete", testToken, `{"downloader":{"type":"x"}}`)
	if res.StatusCode != http.StatusBadRequest || out["error"] != "bad config" {
		t.Fatalf("status=%d body=%v", res.StatusCode, out)
	}
}

func TestWizardRoutesRejectMalformedBody(t *testing.T) {
	h := testServer(&fakeBackend{})
	for _, path := range []string{"/api/wizard/test-downloader", "/api/wizard/test-site", "/api/wizard/complete"} {
		res, out := postJSON(t, h, path, testToken, "{not json")
		if res.StatusCode != http.StatusBadRequest || out["error"] == "" {
			t.Fatalf("%s: status=%d body=%v", path, res.StatusCode, out)
		}
	}
}
