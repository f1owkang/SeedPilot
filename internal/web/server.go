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

type Backend interface {
	Snapshot() Snapshot
	RecentResults(limit int) []store.ReseedResult
	RecentMappings(limit int) []store.MappingRecord
	TriggerPass(ctx context.Context) error
}

func New(b Backend, token string) http.Handler {
	mux := http.NewServeMux()
	api := http.NewServeMux()
	api.Handle("GET /api/status", auth(token, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, b.Snapshot())
	})))
	api.Handle("GET /api/results", auth(token, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		limit := parseLimit(r, 50)
		writeJSON(w, http.StatusOK, map[string]any{"results": b.RecentResults(limit)})
	})))
	api.Handle("GET /api/records", auth(token, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		limit := parseLimit(r, 100)
		writeJSON(w, http.StatusOK, map[string]any{"records": b.RecentMappings(limit)})
	})))
	api.Handle("POST /api/run", auth(token, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = b.TriggerPass(r.Context())
		writeJSON(w, http.StatusAccepted, map[string]bool{"ok": true})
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
