package downloader_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/seedpilot/seedpilot/internal/config"
	"github.com/seedpilot/seedpilot/internal/downloader"
)

type fakeQB struct {
	srv        *httptest.Server
	loginCalls atomic.Int32
	addCalls   atomic.Int32
	addSave    atomic.Value
	addOK      bool
}

func newFakeQB(t *testing.T, torrents []map[string]any) *fakeQB {
	t.Helper()
	f := &fakeQB{addOK: true}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v2/auth/login", func(w http.ResponseWriter, r *http.Request) {
		f.loginCalls.Add(1)
		if err := r.ParseForm(); err != nil || r.Form.Get("username") == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "SID", Value: "sess123"})
		_, _ = w.Write([]byte("Ok."))
	})
	mux.HandleFunc("/api/v2/torrents/info", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("hashes") == "" && r.Header.Get("Cookie") == "" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(torrents)
	})
	mux.HandleFunc("/api/v2/torrents/add", func(w http.ResponseWriter, r *http.Request) {
		f.addCalls.Add(1)
		_ = r.ParseMultipartForm(1 << 20)
		if f.addSave.Load() == nil {
			f.addSave.Store(r.MultipartForm.Value["savepath"])
		}
		if !f.addOK {
			_, _ = w.Write([]byte("Fails."))
			return
		}
		_, _ = w.Write([]byte("Ok."))
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

func qbClient(t *testing.T, base string) downloader.Client {
	t.Helper()
	c, err := downloader.New(config.DownloaderConfig{Type: "qbittorrent", URL: base, Username: "admin"})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestQBListTorrentsMapsStates(t *testing.T) {
	f := newFakeQB(t, []map[string]any{
		{"hash": "aaa", "name": "A", "size": 111, "state": "stalledUP"},
		{"hash": "bbb", "name": "B", "size": 222, "state": "pausedDL"},
		{"hash": "ccc", "name": "C", "size": 333, "state": "metaDL"},
		{"hash": "ddd", "name": "D", "size": 444, "state": "weird"},
	})
	c := qbClient(t, f.srv.URL)
	got, err := c.ListTorrents(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 {
		t.Fatalf("len=%d", len(got))
	}
	if got[0].State != downloader.StateSeeding || got[1].State != downloader.StatePaused ||
		got[2].State != downloader.StateDownloading || got[3].State != downloader.StateUnknown {
		t.Fatalf("states = %+v", got)
	}
	if got[0].InfoHash != "aaa" || got[0].Size != 111 {
		t.Fatalf("fields = %+v", got[0])
	}
	if f.loginCalls.Load() != 1 {
		t.Fatalf("login calls = %d", f.loginCalls.Load())
	}
}

func TestQBAddTorrentSendsFileAndSavepath(t *testing.T) {
	f := newFakeQB(t, nil)
	c := qbClient(t, f.srv.URL)
	err := c.AddTorrent(context.Background(), []byte("d4:infod4:name1:xee"), "/data/x")
	if err != nil {
		t.Fatal(err)
	}
	if f.addCalls.Load() != 1 {
		t.Fatalf("add calls = %d", f.addCalls.Load())
	}
	saves := f.addSave.Load().([]string)
	if len(saves) != 1 || saves[0] != "/data/x" {
		t.Fatalf("savepath = %v", saves)
	}
}

func TestQBAddTorrentWithoutSavepathOmitsField(t *testing.T) {
	f := newFakeQB(t, nil)
	c := qbClient(t, f.srv.URL)
	if err := c.AddTorrent(context.Background(), []byte("d4:infod4:name1:xee"), ""); err != nil {
		t.Fatal(err)
	}
	saves, _ := f.addSave.Load().([]string)
	if len(saves) != 0 {
		t.Fatalf("savepath should be omitted, got %v", saves)
	}
}

func TestQBAddTorrentFailureBody(t *testing.T) {
	f := newFakeQB(t, nil)
	f.addOK = false
	c := qbClient(t, f.srv.URL)
	if err := c.AddTorrent(context.Background(), []byte("xx"), ""); err == nil {
		t.Fatal("expected failure on Fails. body")
	}
}

func TestQBReLoginOn403(t *testing.T) {
	var first atomic.Bool
	first.Store(true)
	var loginCalls atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v2/auth/login", func(w http.ResponseWriter, r *http.Request) {
		loginCalls.Add(1)
		http.SetCookie(w, &http.Cookie{Name: "SID", Value: "s"})
		_, _ = w.Write([]byte("Ok."))
	})
	mux.HandleFunc("/api/v2/torrents/info", func(w http.ResponseWriter, r *http.Request) {
		if first.CompareAndSwap(true, false) {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		_ = json.NewEncoder(w).Encode([]map[string]any{})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := qbClient(t, srv.URL)
	got, err := c.ListTorrents(context.Background())
	if err != nil {
		t.Fatalf("after re-login: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("got=%+v", got)
	}
	if loginCalls.Load() < 2 {
		t.Fatalf("expected >=2 logins, got %d", loginCalls.Load())
	}
}

func TestQBListTorrentsRejectsOversizedResponse(t *testing.T) {
	items := make([]map[string]any, 110000)
	for i := range items {
		items[i] = map[string]any{"hash": "aaa", "name": "n", "size": 1, "state": "uploading"}
	}
	big, _ := json.Marshal(items)
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v2/auth/login", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "SID", Value: "s"})
		_, _ = w.Write([]byte("Ok."))
	})
	mux.HandleFunc("/api/v2/torrents/info", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(big)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := qbClient(t, srv.URL)
	if _, err := c.ListTorrents(context.Background()); err == nil {
		t.Fatal("expected error for oversized response")
	}
}

func TestQB52Login204AndPrefixedCookie(t *testing.T) {
	var seenCookieName string
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v2/auth/login", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "QBT_SID_8080", Value: "sid52"})
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/api/v2/torrents/info", func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("QBT_SID_8080")
		if err != nil || c.Value != "sid52" {
			t.Fatalf("echoed cookie wrong: %v %v", c, err)
		}
		seenCookieName = "QBT_SID_8080"
		_ = json.NewEncoder(w).Encode([]map[string]any{})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := qbClient(t, srv.URL)
	if _, err := c.ListTorrents(context.Background()); err != nil {
		t.Fatalf("qB>=5.2 login failed: %v", err)
	}
	if seenCookieName != "QBT_SID_8080" {
		t.Fatal("QBT_SID_ prefixed cookie was not sent on follow-up request")
	}
}
