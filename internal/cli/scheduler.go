package cli

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

func ServeLoop(ctx context.Context, pass func(context.Context), interval time.Duration, logger *slog.Logger) error {
	if interval <= 0 {
		return fmt.Errorf("schedule interval must be positive, got %s", interval)
	}
	var running sync.Mutex
	runOnce := func() {
		if !running.TryLock() {
			logger.Warn("previous pass still running; skipping tick")
			return
		}
		defer running.Unlock()
		pass(ctx)
	}
	runOnce()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			runOnce()
		}
	}
}
