package web

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/seedpilot/seedpilot/internal/store"
)

type Snapshot struct {
	Pushed   int       `json:"pushed"`
	Failed   int       `json:"failed"`
	Skipped  int       `json:"skipped"`
	NetNew   int       `json:"net_new"`
	NetTotal int       `json:"net_total"`
	LastRun  time.Time `json:"last_run"`
}

type DownloaderTorrent struct {
	Downloader string `json:"downloader"`
	InfoHash   string `json:"info_hash"`
	Name       string `json:"name"`
	Size       int64  `json:"size"`
	State      string `json:"state"`
}

type ResultsFilter struct {
	Status string
	Limit  int
	Offset int
}

var validResultStatuses = map[string]bool{
	store.StatusPushed: true, store.StatusFailed: true,
	store.StatusSkipped: true, store.StatusMatched: true,
}

type Backend interface {
	Snapshot() Snapshot
	RecentResults(f ResultsFilter) ([]store.ReseedResult, int)
	RecentMappings(limit int) []store.MappingRecord
	TriggerPass(ctx context.Context) error
	TestDownloader(ctx context.Context, d DownloaderTest) TestResult
	TestSite(ctx context.Context, s SiteTest) TestResult
	ApplyWizard(w WizardPayload) error
	CurrentConfig() ConfigView
	ApplySettings(s SettingsPayload) error
	DownloaderTorrents(ctx context.Context) []DownloaderTorrent
}

func New(b Backend, token string) http.Handler {
	mux := http.NewServeMux()
	api := http.NewServeMux()
	api.Handle("GET /api/status", auth(token, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, b.Snapshot())
	})))
	api.Handle("GET /api/results", auth(token, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rows, total := b.RecentResults(parseResultsFilter(r))
		writeJSON(w, http.StatusOK, map[string]any{"results": rows, "total": total})
	})))
	api.Handle("GET /api/records", auth(token, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		limit := parseLimit(r, 100)
		writeJSON(w, http.StatusOK, map[string]any{"records": b.RecentMappings(limit)})
	})))
	api.Handle("GET /api/torrents", auth(token, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"torrents": b.DownloaderTorrents(r.Context())})
	})))
	api.Handle("POST /api/run", auth(token, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = b.TriggerPass(r.Context())
		writeJSON(w, http.StatusAccepted, map[string]bool{"ok": true})
	})))
	api.Handle("POST /api/wizard/test-downloader", auth(token, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var d DownloaderTest
		if !decodeJSON(w, r, &d) {
			return
		}
		writeJSON(w, http.StatusOK, b.TestDownloader(r.Context(), d))
	})))
	api.Handle("POST /api/wizard/test-site", auth(token, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var s SiteTest
		if !decodeJSON(w, r, &s) {
			return
		}
		writeJSON(w, http.StatusOK, b.TestSite(r.Context(), s))
	})))
	api.Handle("POST /api/wizard/complete", auth(token, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p WizardPayload
		if !decodeJSON(w, r, &p) {
			return
		}
		if err := b.ApplyWizard(p); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	})))
	api.Handle("GET /api/config", auth(token, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, b.CurrentConfig())
	})))
	api.Handle("POST /api/settings", auth(token, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var s SettingsPayload
		if !decodeJSON(w, r, &s) {
			return
		}
		if err := b.ApplySettings(s); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	})))
	mux.Handle("/api/", api)
	index := IndexHTML()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(index)
			return
		}
		DistHandler().ServeHTTP(w, r)
	})
	return mux
}

func auth(token string, next http.Handler) http.Handler {
	want := []byte(token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := []byte(r.Header.Get("X-SeedPilot-Token"))
		if token == "" || subtle.ConstantTimeCompare(got, want) != 1 {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func parseLimit(r *http.Request, def int) int {
	q := r.URL.Query().Get("limit")
	if q == "" {
		return def
	}
	n, err := strconv.Atoi(q)
	if err != nil || n <= 0 {
		return def
	}
	if n > 200 {
		n = 200
	}
	return n
}

func parseResultsFilter(r *http.Request) ResultsFilter {
	q := r.URL.Query()
	st := q.Get("status")
	if !validResultStatuses[st] {
		st = ""
	}
	return ResultsFilter{Status: st, Limit: parseLimit(r, 50), Offset: parseOffset(q.Get("offset"))}
}

func parseOffset(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func GenerateToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
