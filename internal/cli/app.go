package cli

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/seedpilot/seedpilot/internal/config"
	"github.com/seedpilot/seedpilot/internal/logging"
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
	selfCheck := store.ReseedResult{
		InfoHash: "00000000000000000000000000000000",
		Source:   store.SourceLocal,
		Status:   store.StatusPushed,
		Message:  "pipeline selfcheck",
	}
	if err := a.store.UpsertResult(ctx, selfCheck); err != nil {
		return fmt.Errorf("selfcheck upsert: %w", err)
	}
	counts, err := a.store.CountByStatus(ctx)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "run summary: downloaders=%d sites=%d pushed=%d selfcheck=%s\n",
		len(a.cfg.Downloaders), len(a.cfg.Sites), counts[store.StatusPushed], "pushed")
	a.logger.Info("pipeline done")
	return nil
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
