package cli_test

import (
	"context"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"github.com/seedpilot/seedpilot/internal/cli"
)

func discardSlog() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestServeLoopRunsImmediatelyThenOnTicks(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var passes atomic.Int32
	pass := func(c context.Context) { passes.Add(1) }
	done := make(chan error, 1)
	go func() { done <- cli.ServeLoop(ctx, pass, 40*time.Millisecond, discardSlog()) }()
	deadline := time.Now().Add(300 * time.Millisecond)
	for time.Now().Before(deadline) {
		if passes.Load() >= 3 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("loop error: %v", err)
	}
	if got := passes.Load(); got < 3 {
		t.Fatalf("passes = %d, want >=3 (immediate + ticks)", got)
	}
}

func TestServeLoopSkipsOverlappingPass(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var inPass atomic.Int32
	release := make(chan struct{})
	pass := func(c context.Context) {
		inPass.Add(1)
		<-release
	}
	done := make(chan error, 1)
	go func() { done <- cli.ServeLoop(ctx, pass, 10*time.Millisecond, discardSlog()) }()
	for inPass.Load() == 0 {
		time.Sleep(2 * time.Millisecond)
	}
	time.Sleep(60 * time.Millisecond)
	close(release)
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if n := inPass.Load(); n != 1 {
		t.Fatalf("overlapping pass executed: %d", n)
	}
}

func TestServeLoopInvalidInterval(t *testing.T) {
	if err := cli.ServeLoop(context.Background(), func(context.Context) {}, 0, discardSlog()); err == nil {
		t.Fatal("expected error for zero interval")
	}
}
