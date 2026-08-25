package sitesearch

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/seedpilot/seedpilot/internal/config"
)

type SearchResult struct {
	ID    string
	Title string
	Size  int64
}

type Searcher interface {
	Name() string
	Search(ctx context.Context, title string) ([]SearchResult, error)
	Download(ctx context.Context, id string) ([]byte, error)
}

type nexusSearcher struct {
	cfg    config.SiteConfig
	cookie string
	client *http.Client
}

func NewSearcher(cfg config.SiteConfig, httpClient *http.Client) (Searcher, error) {
	cookie := ""
	switch {
	case cfg.PlainCookie != "":
		cookie = cfg.PlainCookie
	case cfg.Cookie != "":
		resolved, err := cfg.Cookie.Resolve()
		if err != nil {
			return nil, err
		}
		cookie = resolved
	}
	return NewSearcherWithCookie(cfg, cookie, httpClient)
}

func NewSearcherWithCookie(cfg config.SiteConfig, cookieValue string, httpClient *http.Client) (Searcher, error) {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	return &nexusSearcher{cfg: cfg, cookie: cookieValue, client: httpClient}, nil
}

func (s *nexusSearcher) Name() string { return s.cfg.Name }

var (
	detailsRe = regexp.MustCompile(`details\.php\?id=(\d+)`)
	titleRe   = regexp.MustCompile(`<a href="details\.php\?id=(\d+)"[^>]*>(?:<[^>]+>)?([^<]+)`)
	sizeRe    = regexp.MustCompile(`(?i)([\d.]+)\s*(TiB|GiB|MiB|KiB|TB|GB|MB|KB|B)`)
)

func (s *nexusSearcher) Search(ctx context.Context, title string) ([]SearchResult, error) {
	target := s.cfg.BaseURL + strings.ReplaceAll(s.cfg.SearchPath, "{title}", url.QueryEscape(title))
	body, err := s.fetch(ctx, target, 8<<20)
	if err != nil {
		return nil, fmt.Errorf("site %s search: %w", s.cfg.Name, err)
	}
	var out []SearchResult
	for _, chunk := range splitRows(string(body)) {
		m := titleRe.FindStringSubmatch(chunk)
		if m == nil {
			continue
		}
		id, title := m[1], m[2]
		sizeIdx := strings.Index(chunk, m[0]) + len(m[0])
		sizeMatch := sizeRe.FindStringSubmatch(chunk[sizeIdx:])
		if sizeMatch == nil {
			continue
		}
		size, err := ParseSize(sizeMatch[1] + sizeMatch[2])
		if err != nil {
			continue
		}
		out = append(out, SearchResult{ID: id, Title: title, Size: size})
	}
	return out, nil
}

func splitRows(page string) []string {
	rows := strings.Split(page, "<tr>")
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		if i := strings.Index(r, "</tr>"); i >= 0 {
			r = r[:i]
		}
		if detailsRe.MatchString(r) {
			out = append(out, r)
		}
	}
	return out
}

func (s *nexusSearcher) Download(ctx context.Context, id string) ([]byte, error) {
	target := s.cfg.BaseURL + strings.ReplaceAll(s.cfg.DownloadPath, "{id}", url.QueryEscape(id))
	body, err := s.fetch(ctx, target, 32<<20)
	if err != nil {
		return nil, fmt.Errorf("site %s download id %s: %w", s.cfg.Name, id, err)
	}
	if len(body) == 0 {
		return nil, fmt.Errorf("site %s download id %s: empty response", s.cfg.Name, id)
	}
	return body, nil
}

func (s *nexusSearcher) fetch(ctx context.Context, target string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "SeedPilot/0.1")
	if s.cookie != "" {
		req.Header.Set("Cookie", s.cookie)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, resp.Body)
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, limit))
}
