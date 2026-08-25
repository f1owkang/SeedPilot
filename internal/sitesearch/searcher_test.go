package sitesearch_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/seedpilot/seedpilot/internal/config"
	"github.com/seedpilot/seedpilot/internal/sitesearch"
)

const fixtureHTML = `
<table>
<tr><td><a href="details.php?id=101" title="Ubuntu"><b>Ubuntu.24.04.ISO</b></a></td><td>1.46GB</td><td>33</td></tr>
<tr><td>noise row without link</td></tr>
<tr><td><a href="details.php?id=102">Some.Release.2026.1080p-GROUP</a></td><td class="rowfollow">768.5MB</td></tr>
<tr><td><a href="details.php?id=103">Partial.Row.No.Size</a></td></tr>
</table>`

func newTestSiteWithBody(t *testing.T, html string, body []byte) (config.SiteConfig, *httptest.Server) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/torrents.php", func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.RawQuery, "search=") {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if c := r.Header.Get("Cookie"); c != "uid=1; pass=abc" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		_, _ = w.Write([]byte(html))
	})
	mux.HandleFunc("/download.php", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("id") != "101" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write(body)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	cfg := config.SiteConfig{
		Name:         "testsite",
		BaseURL:      srv.URL,
		Cookie:       "TEST_SITE_COOKIE",
		SearchPath:   "/torrents.php?search={title}&incldead=0",
		DownloadPath: "/download.php?id={id}",
	}
	return cfg, srv
}

func newTestSite(t *testing.T, html string, torrentBody string) (config.SiteConfig, *httptest.Server) {
	t.Helper()
	return newTestSiteWithBody(t, html, []byte(torrentBody))
}

func TestSearcherParsesRows(t *testing.T) {
	t.Setenv("TEST_SITE_COOKIE", "uid=1; pass=abc")
	cfg, _ := newTestSite(t, fixtureHTML, "")
	s, err := sitesearch.NewSearcher(cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Search(context.Background(), "ubuntu")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("results = %+v", got)
	}
	if got[0].ID != "101" || got[0].Title != "Ubuntu.24.04.ISO" || got[0].Size != 1460000000 {
		t.Fatalf("r0 = %+v", got[0])
	}
	if got[1].ID != "102" || got[1].Title != "Some.Release.2026.1080p-GROUP" || got[1].Size != 768500000 {
		t.Fatalf("r1 = %+v", got[1])
	}
}

func TestSearcherUsesAnchorIDNotFirstIdInRow(t *testing.T) {
	t.Setenv("TEST_SITE_COOKIE", "uid=1; pass=abc")
	hostile := `<table><tr><td><img src="pic/details.php?id=555.png"><a href="details.php?id=42">Real.Title</a></td><td>10MB</td></tr></table>`
	cfg, _ := newTestSite(t, hostile, "")
	s, _ := sitesearch.NewSearcher(cfg, nil)
	got, err := s.Search(context.Background(), "real")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "42" || got[0].Title != "Real.Title" || got[0].Size != 10000000 {
		t.Fatalf("results = %+v", got)
	}
}

func TestSearcherDownload(t *testing.T) {
	t.Setenv("TEST_SITE_COOKIE", "uid=1; pass=abc")
	raw := "TORRENT-BYTES"
	cfg, _ := newTestSite(t, fixtureHTML, raw)
	s, _ := sitesearch.NewSearcher(cfg, nil)
	got, err := s.Download(context.Background(), "101")
	if err != nil || string(got) != raw {
		t.Fatalf("got=%q err=%v", got, err)
	}
	if _, err := s.Download(context.Background(), "999"); err == nil {
		t.Fatal("expected error for missing id")
	}
}

func TestSearcherDownloadAllowsLargeTorrentFiles(t *testing.T) {
	t.Setenv("TEST_SITE_COOKIE", "uid=1; pass=abc")
	big := bytes.Repeat([]byte("x"), 9<<20)
	cfg, srv := newTestSiteWithBody(t, fixtureHTML, big)
	_ = srv
	s, _ := sitesearch.NewSearcher(cfg, nil)
	got, err := s.Download(context.Background(), "101")
	if err != nil || len(got) != len(big) {
		t.Fatalf("len=%d err=%v", len(got), err)
	}
}

func TestSearcherBadCookieEnv(t *testing.T) {
	cfg, _ := newTestSite(t, "", "")
	cfg.Cookie = "DEFINITELY_UNSET_ENV_XYZZY"
	if _, err := sitesearch.NewSearcher(cfg, nil); err == nil {
		t.Fatal("expected resolve error")
	}
}
