package web_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/seedpilot/seedpilot/internal/store"
	"github.com/seedpilot/seedpilot/internal/web"
)

type fakeBackend struct {
	triggers     int
	results      []store.ReseedResult
	resultsTotal int
	resultsQs    []web.ResultsFilter
	mappings     []store.MappingRecord
	snap        web.Snapshot
	dlProbes    []web.DownloaderTest
	siteProbes  []web.SiteTest
	applies     []web.WizardPayload
	dlResult    web.TestResult
	siteResult  web.TestResult
	applyErr    error
	settings    []web.SettingsPayload
	torrents    []web.DownloaderTorrent
	settingsErr error
	view        web.ConfigView
}

func (f *fakeBackend) Snapshot() web.Snapshot                         { return f.snap }
func (f *fakeBackend) RecentResults(flt web.ResultsFilter) ([]store.ReseedResult, int) {
	f.resultsQs = append(f.resultsQs, flt)
	return f.results, f.resultsTotal
}
func (f *fakeBackend) RecentMappings(limit int) []store.MappingRecord { return f.mappings }
func (f *fakeBackend) TriggerPass(ctx context.Context) error          { f.triggers++; return nil }
func (f *fakeBackend) DownloaderTorrents(ctx context.Context) []web.DownloaderTorrent {
	return f.torrents
}

const testToken = "tok123"

func testServer(b *fakeBackend) http.Handler { return web.New(b, testToken) }

func get(t *testing.T, h http.Handler, path, token string) (*http.Response, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		req.Header.Set("X-SeedPilot-Token", token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	res := w.Result()
	var body map[string]any
	_ = json.NewDecoder(res.Body).Decode(&body)
	return res, body
}

func TestAuthRejectsMissingOrWrongToken(t *testing.T) {
	h := testServer(&fakeBackend{})
	for _, tok := range []string{"", "wrong"} {
		res, _ := get(t, h, "/api/status", tok)
		if res.StatusCode != http.StatusUnauthorized {
			t.Fatalf("token %q: status %d", tok, res.StatusCode)
		}
	}
}

func TestStatusReturnsSnapshot(t *testing.T) {
	b := &fakeBackend{snap: web.Snapshot{Pushed: 7, NetTotal: 3}}
	h := testServer(b)
	res, body := get(t, h, "/api/status", testToken)
	if res.StatusCode != 200 {
		t.Fatalf("status=%d", res.StatusCode)
	}
	if body["pushed"].(float64) != 7 || body["net_total"].(float64) != 3 {
		t.Fatalf("body=%v", body)
	}
}

func TestRunTriggersPass(t *testing.T) {
	b := &fakeBackend{}
	h := testServer(b)
	req, _ := http.NewRequest(http.MethodPost, "/api/run", nil)
	req.Header.Set("X-SeedPilot-Token", testToken)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 202 || b.triggers != 1 {
		t.Fatalf("code=%d triggers=%d", w.Code, b.triggers)
	}
}

func TestResultsAndRecordsLists(t *testing.T) {
	b := &fakeBackend{results: []store.ReseedResult{{InfoHash: "aa", Title: "T"}}, mappings: []store.MappingRecord{{HashA: "a", HashB: "b"}}}
	h := testServer(b)
	res, body := get(t, h, "/api/results?limit=10", testToken)
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode)
	}
	arr := body["results"].([]any)
	if len(arr) != 1 || arr[0].(map[string]any)["title"] != "T" {
		t.Fatalf("results=%v", body)
	}
	_, body = get(t, h, "/api/records", testToken)
	if len(body["records"].([]any)) != 1 {
		t.Fatal("records missing")
	}
}

func TestGetResultsParsesFilter(t *testing.T) {
	fb := &fakeBackend{resultsTotal: 7}
	h := web.New(fb, testToken)
	req := httptest.NewRequest("GET", "/api/results?status=failed&limit=20&offset=40", nil)
	req.Header.Set("X-SeedPilot-Token", testToken)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(fb.resultsQs) != 1 {
		t.Fatal("backend not called")
	}
	got := fb.resultsQs[0]
	if got.Status != "failed" || got.Limit != 20 || got.Offset != 40 {
		t.Fatalf("filter = %+v", got)
	}
	// 白名单外 status 归一化为空
	req2 := httptest.NewRequest("GET", "/api/results?status=bogus", nil)
	req2.Header.Set("X-SeedPilot-Token", testToken)
	h.ServeHTTP(httptest.NewRecorder(), req2)
	if fb.resultsQs[1].Status != "" {
		t.Fatalf("bogus status must normalize to empty, got %q", fb.resultsQs[1].Status)
	}
	// 响应体 total 为后端返回的已知值
	var body struct {
		Total int `json:"total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if body.Total != 7 {
		t.Fatalf("total = %d, want 7", body.Total)
	}
}

func TestTorrentsReturnsLiveDownloaderState(t *testing.T) {
	b := &fakeBackend{torrents: []web.DownloaderTorrent{
		{Downloader: "http://qb:8080", InfoHash: "aa", Name: "Some.Release", Size: 100, State: "seeding"},
	}}
	h := testServer(b)
	res, body := get(t, h, "/api/torrents", testToken)
	if res.StatusCode != 200 {
		t.Fatalf("status=%d", res.StatusCode)
	}
	arr := body["torrents"].([]any)
	if len(arr) != 1 || arr[0].(map[string]any)["state"] != "seeding" || arr[0].(map[string]any)["downloader"] != "http://qb:8080" {
		t.Fatalf("torrents=%v", body)
	}
}

func TestIndexFallbackServedWithoutAuth(t *testing.T) {
	h := testServer(&fakeBackend{})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "<html") {
		t.Fatalf("index fallback broken: %d", w.Code)
	}
}
