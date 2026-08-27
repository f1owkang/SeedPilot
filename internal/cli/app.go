package cli

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/seedpilot/seedpilot/internal/config"
	"github.com/seedpilot/seedpilot/internal/downloader"
	"github.com/seedpilot/seedpilot/internal/logging"
	"github.com/seedpilot/seedpilot/internal/net"
	"github.com/seedpilot/seedpilot/internal/reseed"
	"github.com/seedpilot/seedpilot/internal/sitesearch"
	"github.com/seedpilot/seedpilot/internal/store"
	"github.com/seedpilot/seedpilot/internal/web"
)

type Matcher interface {
	Name() string
	Match(ctx context.Context, hashes [][]byte) ([]net.Record, error)
}

type App struct {
	cfg      *config.Config
	cfgPath  string
	logger   *slog.Logger
	store    *store.Store
	matcher  Matcher
	acquirer *reseed.Acquirer
	out      io.Writer
	passMu   sync.Mutex
	cfgMu    sync.Mutex
	acqMu    sync.Mutex
}

func NewApp(cfg *config.Config, cfgPath string) (*App, error) {
	logger := logging.New(cfg.Log.Level, os.Stdout)
	st, err := store.Open(storePath())
	if err != nil {
		return nil, err
	}
	return NewAppWithComponents(cfg, cfgPath, logger, st, nil, os.Stdout), nil
}

func NewAppWithComponents(cfg *config.Config, cfgPath string, logger *slog.Logger, st *store.Store, m Matcher, out io.Writer) *App {
	return &App{cfg: cfg, cfgPath: cfgPath, logger: logger, store: st, matcher: m, out: out}
}

func (a *App) SetMatcher(m Matcher) { a.matcher = m }

func (a *App) SetAcquirer(aq *reseed.Acquirer) {
	a.acqMu.Lock()
	defer a.acqMu.Unlock()
	a.acquirer = aq
}

func (a *App) Close() error {
	return a.store.Close()
}

func (a *App) Cfg() *config.Config {
	a.cfgMu.Lock()
	defer a.cfgMu.Unlock()
	return a.cfg
}

func (a *App) currentAcquirer() *reseed.Acquirer {
	a.acqMu.Lock()
	defer a.acqMu.Unlock()
	return a.acquirer
}

func (a *App) CfgPath() string      { return a.cfgPath }
func (a *App) Store() *store.Store  { return a.store }
func (a *App) Logger() *slog.Logger { return a.logger }

type Snapshot = web.Snapshot

const recentLimitCap = 200

func clampListLimit(limit int) int {
	switch {
	case limit <= 0:
		return -1
	case limit > recentLimitCap:
		return recentLimitCap
	default:
		return limit
	}
}

func (a *App) Snapshot() Snapshot {
	ctx := context.Background()
	snap := Snapshot{}
	if counts, err := a.store.CountByStatus(ctx); err != nil {
		a.logger.Warn("count results failed", "err", err)
	} else {
		snap.Pushed = counts[store.StatusPushed]
		snap.Failed = counts[store.StatusFailed]
		snap.Skipped = counts[store.StatusSkipped]
	}
	if netTotal, err := a.store.CountMappings(ctx); err != nil {
		a.logger.Warn("count mappings failed", "err", err)
	} else {
		snap.NetTotal = netTotal
	}
	if recent, _, err := a.store.ListResults(ctx, store.ResultsQuery{Limit: 1}); err != nil {
		a.logger.Warn("list results failed", "err", err)
	} else if len(recent) > 0 {
		snap.LastRun = recent[0].CreatedAt
	}
	return snap
}

func (a *App) RecentResults(f web.ResultsFilter) ([]store.ReseedResult, int) {
	return a.listResults(store.ResultsQuery{Status: f.Status, Limit: f.Limit, Offset: f.Offset})
}

func (a *App) listResults(q store.ResultsQuery) ([]store.ReseedResult, int) {
	rows, total, err := a.store.ListResults(context.Background(), q)
	if err != nil {
		a.logger.Warn("list results failed", "err", err)
		return nil, 0
	}
	return rows, total
}

func (a *App) RecentMappings(limit int) []store.MappingRecord {
	rows, err := a.store.ListMappings(context.Background(), clampListLimit(limit))
	if err != nil {
		a.logger.Warn("list mappings failed", "err", err)
		return nil
	}
	return rows
}

func (a *App) TriggerPass(ctx context.Context) error {
	return a.RunOnce(ctx, false)
}

func (a *App) DownloaderTorrents(ctx context.Context) []web.DownloaderTorrent {
	cfg := a.Cfg()
	var out []web.DownloaderTorrent
	for i, dc := range cfg.Downloaders {
		client, err := downloader.New(dc)
		if err != nil {
			a.logger.Warn("list torrents: downloader unavailable", "index", i, "url", dc.URL, "err", err)
			continue
		}
		torrents, err := client.ListTorrents(ctx)
		if err != nil {
			a.logger.Warn("list torrents failed", "index", i, "url", dc.URL, "err", err)
			continue
		}
		for _, t := range torrents {
			out = append(out, web.DownloaderTorrent{
				Downloader: dc.URL,
				InfoHash:   t.InfoHash,
				Name:       t.Name,
				Size:       t.Size,
				State:      string(t.State),
			})
		}
	}
	return out
}

const probeQuery = "test"

func (a *App) TestDownloader(ctx context.Context, d web.DownloaderTest) web.TestResult {
	client, err := downloader.NewWithCredentials(d.Type, d.URL, d.Username, d.Password)
	if err != nil {
		return web.TestResult{Detail: err.Error()}
	}
	torrents, err := client.ListTorrents(ctx)
	if err != nil {
		return web.TestResult{Detail: err.Error()}
	}
	return web.TestResult{OK: true, Count: int64(len(torrents))}
}

func (a *App) TestSite(ctx context.Context, s web.SiteTest) web.TestResult {
	searcher, err := sitesearch.NewSearcherWithCookie(config.SiteConfig{
		Name:         s.Name,
		BaseURL:      s.BaseURL,
		SearchPath:   s.SearchPath,
		DownloadPath: s.DownloadPath,
	}, s.Cookie, nil)
	if err != nil {
		return web.TestResult{Detail: err.Error()}
	}
	results, err := searcher.Search(ctx, probeQuery)
	if err != nil {
		return web.TestResult{Detail: err.Error()}
	}
	return web.TestResult{OK: true, Count: int64(len(results))}
}

func (a *App) ApplyWizard(w web.WizardPayload) error {
	a.cfgMu.Lock()
	next := *a.cfg
	a.cfgMu.Unlock()
	next.Downloaders = []config.DownloaderConfig{{
		Type:          w.Downloader.Type,
		URL:           w.Downloader.URL,
		Username:      w.Downloader.Username,
		PlainPassword: w.Downloader.Password,
	}}
	sites := make([]config.SiteConfig, 0, len(w.Sites))
	for _, s := range w.Sites {
		sites = append(sites, config.SiteConfig{
			Name:         s.Name,
			BaseURL:      s.BaseURL,
			PlainCookie:  s.Cookie,
			SearchPath:   s.SearchPath,
			DownloadPath: s.DownloadPath,
		})
	}
	next.Sites = sites
	if w.IntervalMinutes > 0 {
		next.Schedule.Interval = config.Duration(time.Duration(w.IntervalMinutes) * time.Minute)
	}
	if w.DataRoot != "" {
		next.Library.DataRoot = w.DataRoot
	}
	if err := next.Validate(); err != nil {
		return fmt.Errorf("wizard config invalid: %w", err)
	}
	if err := config.Save(a.cfgPath, &next); err != nil {
		return fmt.Errorf("save config: %w", err)
	}
	a.cfgMu.Lock()
	a.cfg = &next
	a.cfgMu.Unlock()
	a.reloadAcquirer()
	return nil
}

func (a *App) CurrentConfig() web.ConfigView {
	cfg := a.Cfg()
	return web.ConfigView{
		IntervalMinutes: int(time.Duration(cfg.Schedule.Interval) / time.Minute),
		DataRoot:        cfg.Library.DataRoot,
		NetworkEnabled:  cfg.Network.Enabled,
		Bootstrap:       cfg.Node.Bootstrap,
	}
}

func (a *App) ApplySettings(s web.SettingsPayload) error {
	a.cfgMu.Lock()
	next := *a.cfg
	a.cfgMu.Unlock()
	if s.IntervalMinutes > 0 {
		next.Schedule.Interval = config.Duration(time.Duration(s.IntervalMinutes) * time.Minute)
	}
	next.Library.DataRoot = s.DataRoot
	if s.NetworkEnabled != nil {
		next.Network.Enabled = *s.NetworkEnabled
	}
	if err := next.Validate(); err != nil {
		return fmt.Errorf("settings invalid: %w", err)
	}
	if err := config.Save(a.cfgPath, &next); err != nil {
		return fmt.Errorf("save config: %w", err)
	}
	a.cfgMu.Lock()
	a.cfg = &next
	a.cfgMu.Unlock()
	return nil
}

func (a *App) reloadAcquirer() {
	a.SetAcquirer(buildAcquirer(a.Cfg(), a.logger))
}

type downloaderHandle struct {
	index int
	cfg   config.DownloaderConfig
	cl    downloader.Client
}

func (a *App) RunOnce(ctx context.Context, noNetwork bool) error {
	if !a.passMu.TryLock() {
		a.logger.Warn("pass already running")
		return nil
	}
	defer a.passMu.Unlock()
	cfg := a.Cfg()
	a.logger.Info("pipeline start", "mode", "once", "no_network", noNetwork)
	counts := map[string]int{}
	hashSeen := map[string]bool{}
	var allHashes [][]byte
	var liveClients []downloaderHandle
	for i, dc := range cfg.Downloaders {
		client, err := downloader.New(dc)
		if err != nil {
			a.logger.Warn("downloader unavailable", "index", i, "type", dc.Type, "url", dc.URL, "err", err)
			counts["failed"]++
			a.record(ctx, store.ReseedResult{Source: store.SourceLocal, Status: store.StatusFailed,
				Message: fmt.Sprintf("downloader[%d] %s: %v", i, dc.URL, err)})
			continue
		}
		liveClients = append(liveClients, downloaderHandle{index: i, cfg: dc, cl: client})
	}
	for _, h := range liveClients {
		torrents, herr := h.cl.ListTorrents(ctx)
		if herr != nil {
			a.logger.Warn("collect hashes failed", "index", h.index, "url", h.cfg.URL, "err", herr)
		} else {
			for _, tor := range torrents {
				raw, derr := decodeHashBytes(strings.ToLower(strings.TrimSpace(tor.InfoHash)))
				if derr != nil {
					a.logger.Warn("skip unusable info hash", "hash", tor.InfoHash, "err", derr)
					continue
				}
				key := string(raw)
				if !hashSeen[key] {
					hashSeen[key] = true
					allHashes = append(allHashes, raw)
				}
			}
		}
		engine := reseed.New(h.cl, cfg.Library.WatchDirs, cfg.Library.DataRoot, a.logger)
		results, err := engine.Run(ctx)
		if err != nil {
			a.logger.Warn("engine run failed", "index", h.index, "url", h.cfg.URL, "err", err)
			counts["failed"]++
			a.record(ctx, store.ReseedResult{Source: store.SourceLocal, Status: store.StatusFailed,
				Message: fmt.Sprintf("engine[%d] %s: %v", h.index, h.cfg.URL, err)})
			continue
		}
		for _, r := range results {
			counts[r.Status]++
			a.record(ctx, store.ReseedResult{InfoHash: r.InfoHash, Source: store.SourceLocal,
				Title: r.Name, SizeBytes: r.Size, Status: r.Status, Message: r.Message})
		}
	}
	netNew, acquired := a.runNetworkPhase(ctx, noNetwork, allHashes, liveClients, cfg)
	netTotal := 0
	if n, err := a.store.CountMappings(ctx); err != nil {
		a.logger.Warn("count mappings failed", "err", err)
	} else {
		netTotal = n
	}
	fmt.Fprintf(a.out, "run summary: downloaders=%d sites=%d pushed=%d failed=%d skipped=%d net_new=%d net_total=%d acquired=%d\n",
		len(cfg.Downloaders), len(cfg.Sites), counts["pushed"], counts["failed"], counts["skipped"], netNew, netTotal, acquired)
	a.logger.Info("pipeline done")
	return nil
}

func (a *App) runNetworkPhase(ctx context.Context, noNetwork bool, allHashes [][]byte, clients []downloaderHandle, cfg *config.Config) (int, int) {
	netNew, acquired := 0, 0
	if noNetwork || a.matcher == nil {
		return 0, 0
	}
	if len(allHashes) == 0 && len(cfg.Sites) == 0 {
		return 0, 0
	}
	recs, err := a.matcher.Match(ctx, allHashes)
	if err != nil {
		a.logger.Warn("network match failed", "err", err)
		return 0, 0
	}
	var newRecords []net.Record
	for _, r := range recs {
		isNew, uerr := a.store.UpsertMapping(ctx, toMapping(r))
		if uerr != nil {
			a.logger.Warn("upsert mapping failed", "err", uerr)
			continue
		}
		if isNew {
			netNew++
			newRecords = append(newRecords, r)
		}
	}
	acq := a.currentAcquirer()
	if !noNetwork && acq != nil && len(cfg.Sites) > 0 && len(newRecords) > 0 && len(clients) > 0 {
		acquired = a.acquireRecords(ctx, newRecords, clients, acq, cfg)
	}
	return netNew, acquired
}

func (a *App) acquireRecords(ctx context.Context, recs []net.Record, clients []downloaderHandle, acq *reseed.Acquirer, cfg *config.Config) int {
	acquired := 0
	for _, rec := range recs {
		fetched, err := acq.Fetch(ctx, rec)
		if err != nil {
			a.logger.Warn("acquire failed", "title", rec.Title, "err", err)
			continue
		}
		pushedAny := false
		note := ""
		for _, h := range clients {
			status, pnote, perr := reseed.PrepareAndPush(ctx, h.cl, fetched.Raw, fetched.Name, cfg.Library.DataRoot, a.logger)
			if perr == nil && (status == "pushed" || status == "pushed-unverified") {
				pushedAny = true
				note = pnote
			}
		}
		if pushedAny {
			acquired++
			a.record(ctx, store.ReseedResult{InfoHash: fetched.InfoHashHex, Source: store.SourceNetwork,
				Title: fetched.Name, SizeBytes: fetched.Size, Status: store.StatusPushed,
				Message: joinNonEmpty("acquired via "+fetched.SourceSite, note)})
		} else {
			a.record(ctx, store.ReseedResult{InfoHash: fetched.InfoHashHex, Source: store.SourceNetwork,
				Title: fetched.Name, SizeBytes: fetched.Size, Status: store.StatusFailed,
				Message: "acquisition push failed"})
		}
	}
	return acquired
}

func toMapping(r net.Record) store.MappingRecord {
	return store.MappingRecord{
		HashA:     hex.EncodeToString(r.HashA),
		HashB:     hex.EncodeToString(r.HashB),
		SizeBytes: int64(r.Size),
		Title:     r.Title,
		Sig:       r.Sig[:],
	}
}

func (a *App) record(ctx context.Context, r store.ReseedResult) {
	if err := a.store.UpsertResult(ctx, r); err != nil {
		a.logger.Warn("record result failed", "err", err)
	}
}

func runServe(ctx context.Context, a *App, interval time.Duration, logger *slog.Logger, pass func(context.Context)) error {
	var webSrv *http.Server
	if a.cfg.Web.Enabled {
		token, err := resolveWebToken(a.cfg.Web.Token, tokenDir(a))
		if err != nil {
			return fmt.Errorf("resolve web token: %w", err)
		}
		logger.Info("web ui ready", "url", "http://"+a.cfg.Web.ListenAddr, "token", token)
		webSrv = &http.Server{
			Addr:              a.cfg.Web.ListenAddr,
			Handler:           web.New(a, token),
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       30 * time.Second,
			WriteTimeout:      60 * time.Second,
		}
		go func() {
			if werr := webSrv.ListenAndServe(); werr != nil && !errors.Is(werr, http.ErrServerClosed) {
				logger.Warn("web server stopped", "err", werr)
			}
		}()
	}
	logger.Info("serve loop start")
	err := ServeLoop(ctx, pass, interval, logger)
	logger.Info("serve stopped")
	if webSrv != nil {
		_ = webSrv.Shutdown(context.Background())
	}
	return err
}

func tokenDir(a *App) string {
	return filepath.Dir(storePath())
}

const webTokenFile = "web-token.txt"

// resolveWebToken returns the explicitly configured token, else reuses the
// persisted one across restarts, else generates and persists a fresh token.
func resolveWebToken(configured, dir string) (string, error) {
	if configured != "" {
		return configured, nil
	}
	path := filepath.Join(dir, webTokenFile)
	if data, err := os.ReadFile(path); err == nil {
		if tok := strings.TrimSpace(string(data)); tok != "" {
			return tok, nil
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("read %s: %w", webTokenFile, err)
	}
	tok, err := web.GenerateToken()
	if err != nil {
		return "", fmt.Errorf("generate web token: %w", err)
	}
	if werr := os.WriteFile(path, []byte(tok), 0o600); werr != nil {
		return "", fmt.Errorf("persist %s: %w", webTokenFile, werr)
	}
	return tok, nil
}

func storePath() string {
	if p := os.Getenv("SEEDPILOT_DB"); p != "" {
		return p
	}
	return "seedpilot.db"
}

func joinNonEmpty(parts ...string) string {
	kept := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, "; ")
}
