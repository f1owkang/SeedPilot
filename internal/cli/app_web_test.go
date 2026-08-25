package cli

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/seedpilot/seedpilot/internal/config"
	"github.com/seedpilot/seedpilot/internal/store"
)

func newWebTestApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	cfg := &config.Config{}
	cfg.Schedule.Interval = config.Duration(time.Hour)
	cfg.Log.Level = "error"
	st, err := store.Open(filepath.Join(t.TempDir(), "sp.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return NewAppWithComponents(cfg, "", discardLogger(), st, nil, nil), st
}

func TestTriggerPassIsGuardedAgainstConcurrency(t *testing.T) {
	app, _ := newWebTestApp(t)
	if !app.passMu.TryLock() {
		t.Fatal("setup lock failed")
	}
	defer app.passMu.Unlock()
	if err := app.TriggerPass(context.Background()); err != nil {
		t.Fatalf("guarded trigger must be no-op nil, got %v", err)
	}
}

func TestSnapshotCountsAfterUpserts(t *testing.T) {
	app, st := newWebTestApp(t)
	ctx := context.Background()
	_ = st.UpsertResult(ctx, store.ReseedResult{InfoHash: "h1", Source: store.SourceLocal, MatchedHash: "", Status: store.StatusPushed})
	_ = st.UpsertResult(ctx, store.ReseedResult{InfoHash: "h2", Source: store.SourceLocal, MatchedHash: "", Status: store.StatusFailed})
	_, _ = st.UpsertMapping(ctx, store.MappingRecord{HashA: "a", HashB: "b"})
	snap := app.Snapshot()
	if snap.Pushed != 1 || snap.Failed != 1 || snap.NetTotal != 1 {
		t.Fatalf("snapshot = %+v", snap)
	}
	if snap.LastRun.IsZero() {
		t.Fatal("last run not populated")
	}
}

func TestRecentResultsClampLimit(t *testing.T) {
	app, st := newWebTestApp(t)
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		_ = st.UpsertResult(ctx, store.ReseedResult{InfoHash: string(rune('a'+i)) + strings.Repeat("0", 31), Source: store.SourceLocal, MatchedHash: "", Status: store.StatusSkipped})
	}
	got := app.RecentResults(-5)
	if len(got) != 3 {
		t.Fatalf("negative limit must clamp to all, got %d", len(got))
	}
}

func TestRecentMappingsClampLimit(t *testing.T) {
	app, st := newWebTestApp(t)
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		_, _ = st.UpsertMapping(ctx, store.MappingRecord{HashA: string(rune('a' + i)), HashB: strings.Repeat("0", 32)})
	}
	got := app.RecentMappings(-5)
	if len(got) != 3 {
		t.Fatalf("negative limit must clamp to all, got %d", len(got))
	}
}

func TestCfgPathReturnsConstructorValue(t *testing.T) {
	cfg := &config.Config{}
	cfg.Schedule.Interval = config.Duration(time.Hour)
	cfg.Log.Level = "error"
	st, err := store.Open(filepath.Join(t.TempDir(), "sp.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	app := NewAppWithComponents(cfg, "D:/tmp/config.yaml", discardLogger(), st, nil, nil)
	if got := app.CfgPath(); got != "D:/tmp/config.yaml" {
		t.Fatalf("cfg path = %q, want D:/tmp/config.yaml", got)
	}
}
