package cli

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/seedpilot/seedpilot/internal/config"
	"github.com/seedpilot/seedpilot/internal/downloader"
	"github.com/seedpilot/seedpilot/internal/logging"
	"github.com/seedpilot/seedpilot/internal/reseed"
	"github.com/seedpilot/seedpilot/internal/store"
)

type App struct {
	cfg    *config.Config
	logger *slog.Logger
	store  *store.Store
	out    io.Writer
}

func NewApp(cfg *config.Config) (*App, error) {
	logger := logging.New(cfg.Log.Level, os.Stdout)
	st, err := store.Open(storePath())
	if err != nil {
		return nil, err
	}
	return &App{cfg: cfg, logger: logger, store: st, out: os.Stdout}, nil
}

func (a *App) Close() error {
	return a.store.Close()
}

func (a *App) Cfg() *config.Config  { return a.cfg }
func (a *App) Store() *store.Store  { return a.store }
func (a *App) Logger() *slog.Logger { return a.logger }

func (a *App) RunOnce(ctx context.Context, noNetwork bool) error {
	a.logger.Info("pipeline start", "mode", "once", "no_network", noNetwork)
	counts := map[string]int{}
	for i, dc := range a.cfg.Downloaders {
		client, err := downloader.New(dc)
		if err != nil {
			a.logger.Warn("downloader unavailable", "index", i, "type", dc.Type, "url", dc.URL, "err", err)
			counts["failed"]++
			a.record(ctx, store.ReseedResult{Source: store.SourceLocal, Status: store.StatusFailed,
				Message: fmt.Sprintf("downloader[%d] %s: %v", i, dc.URL, err)})
			continue
		}
		engine := reseed.New(client, a.cfg.Library.WatchDirs, a.cfg.Library.DataRoot, a.logger)
		results, err := engine.Run(ctx)
		if err != nil {
			a.logger.Warn("engine run failed", "index", i, "url", dc.URL, "err", err)
			counts["failed"]++
			a.record(ctx, store.ReseedResult{Source: store.SourceLocal, Status: store.StatusFailed,
				Message: fmt.Sprintf("engine[%d] %s: %v", i, dc.URL, err)})
			continue
		}
		for _, r := range results {
			counts[r.Status]++
			a.record(ctx, store.ReseedResult{InfoHash: r.InfoHash, Source: store.SourceLocal,
				Title: r.Name, SizeBytes: r.Size, Status: r.Status, Message: r.Message})
		}
	}
	fmt.Fprintf(a.out, "run summary: downloaders=%d sites=%d pushed=%d failed=%d skipped=%d\n",
		len(a.cfg.Downloaders), len(a.cfg.Sites), counts["pushed"], counts["failed"], counts["skipped"])
	a.logger.Info("pipeline done")
	return nil
}

func (a *App) record(ctx context.Context, r store.ReseedResult) {
	if err := a.store.UpsertResult(ctx, r); err != nil {
		a.logger.Warn("record result failed", "err", err)
	}
}

func (a *App) Serve(ctx context.Context) error {
	a.logger.Info("serve start", "interval", time.Duration(a.cfg.Schedule.Interval))
	return a.RunOnce(ctx, false)
}

func storePath() string {
	if p := os.Getenv("SEEDPILOT_DB"); p != "" {
		return p
	}
	return "seedpilot.db"
}
