package downloader_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/seedpilot/seedpilot/internal/config"
	"github.com/seedpilot/seedpilot/internal/downloader"
)

type rpcRequest struct {
	Method    string          `json:"method"`
	Arguments json.RawMessage `json:"arguments"`
}

func newFakeTR(t *testing.T, handler func(req rpcRequest, sessionHeader string, w http.ResponseWriter)) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, _, ok := r.BasicAuth()
		if !ok || user != "admin" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		body, _ := io.ReadAll(r.Body)
		var req rpcRequest
		_ = json.Unmarshal(body, &req)
		handler(req, r.Header.Get("X-Transmission-Session-Id"), w)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func writeRPC(w http.ResponseWriter, sessionHeader string, result string, args any) {
	w.Header().Set("Content-Type", "application/json")
	if sessionHeader == "" {
		w.Header().Set("X-Transmission-Session-Id", "SESS-1")
		w.WriteHeader(http.StatusConflict)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"result": result, "arguments": args})
}

func trClient(t *testing.T, base string) downloader.Client {
	t.Helper()
	t.Setenv("TR_PASS_T", "secret")
	c, err := downloader.New(config.DownloaderConfig{Type: "transmission", URL: base, Username: "admin", Password: "TR_PASS_T"})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestTRListTorrents(t *testing.T) {
	srv := newFakeTR(t, func(req rpcRequest, sess string, w http.ResponseWriter) {
		if req.Method != "torrent-get" {
			t.Errorf("method = %s", req.Method)
		}
		writeRPC(w, sess, "success", map[string]any{
			"torrents": []map[string]any{
				{"hashString": "aa11", "name": "N", "totalSize": 5, "status": float64(6)},
				{"hashString": "bb22", "name": "M", "totalSize": 6, "status": float64(0)},
				{"hashString": "cc33", "name": "O", "totalSize": 7, "status": float64(4)},
			},
		})
	})
	got, err := trClient(t, srv.URL).ListTorrents(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].State != downloader.StateSeeding || got[1].State != downloader.StatePaused || got[2].State != downloader.StateDownloading {
		t.Fatalf("got = %+v", got)
	}
}

func TestTRSessionHandshakeRetriesOnceOnly(t *testing.T) {
	calls := 0
	srv := newFakeTR(t, func(req rpcRequest, sess string, w http.ResponseWriter) {
		calls++
		writeRPC(w, sess, "success", map[string]any{"torrents": []any{}})
	})
	if _, err := trClient(t, srv.URL).ListTorrents(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("calls = %d, want 2 (409 then replay)", calls)
	}
}

func TestTRAddTorrentBase64AndDuplicateOK(t *testing.T) {
	var seenMetainfo string
	var seenDir string
	srv := newFakeTR(t, func(req rpcRequest, sess string, w http.ResponseWriter) {
		if req.Method == "torrent-add" {
			var args map[string]any
			_ = json.Unmarshal(req.Arguments, &args)
			seenMetainfo, _ = args["metainfo"].(string)
			seenDir, _ = args["download-dir"].(string)
			writeRPC(w, sess, "duplicate torrent", nil)
			return
		}
		writeRPC(w, sess, "success", map[string]any{"torrents": []any{}})
	})
	data := []byte("TORRENTBYTES")
	if err := trClient(t, srv.URL).AddTorrent(context.Background(), data, "/mnt/x"); err != nil {
		t.Fatal(err)
	}
	if seenMetainfo != base64.StdEncoding.EncodeToString(data) {
		t.Fatalf("metainfo = %q", seenMetainfo)
	}
	if seenDir != "/mnt/x" {
		t.Fatalf("download-dir = %q", seenDir)
	}
}

func TestTRAddTorrentErrorResult(t *testing.T) {
	srv := newFakeTR(t, func(req rpcRequest, sess string, w http.ResponseWriter) {
		if req.Method == "torrent-add" {
			writeRPC(w, sess, "unrecognized info", nil)
			return
		}
		writeRPC(w, sess, "success", map[string]any{"torrents": []any{}})
	})
	if err := trClient(t, srv.URL).AddTorrent(context.Background(), []byte("x"), ""); err == nil {
		t.Fatal("expected error for unrecognized info")
	}
}

func TestTRTorrentState(t *testing.T) {
	srv := newFakeTR(t, func(req rpcRequest, sess string, w http.ResponseWriter) {
		if req.Method == "torrent-get" {
			writeRPC(w, sess, "success", map[string]any{
				"torrents": []map[string]any{{"hashString": "zz", "status": float64(5)}},
			})
			return
		}
	})
	state, err := trClient(t, srv.URL).TorrentState(context.Background(), "zz")
	if err != nil || state != downloader.StateSeeding {
		t.Fatalf("state=%s err=%v", state, err)
	}
}
