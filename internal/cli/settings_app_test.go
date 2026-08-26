package cli

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/seedpilot/seedpilot/internal/config"
	"github.com/seedpilot/seedpilot/internal/store"
	"github.com/seedpilot/seedpilot/internal/web"
)

func newSettingsApp(t *testing.T) (*App, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	base, err := wizardTestConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(filepath.Join(dir, "sp.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return NewAppWithComponents(base, path, discardLogger(), st, nil, nil), dir
}

func TestCurrentConfigReflectsAppConfig(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.Config{}
	cfg.Schedule.Interval = config.Duration(90 * time.Minute)
	cfg.Log.Level = "error"
	cfg.Library.DataRoot = filepath.Join(dir, "lib")
	cfg.Network.Enabled = true
	cfg.Network.MaxQueryPeers = 10
	cfg.Node.Bootstrap = []string{"/ip4/1.2.3.4/tcp/1/p2p/Qm"}
	st, err := store.Open(filepath.Join(dir, "sp.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	app := NewAppWithComponents(cfg, "", discardLogger(), st, nil, nil)

	view := app.CurrentConfig()
	if view.IntervalMinutes != 90 {
		t.Fatalf("interval minutes = %d", view.IntervalMinutes)
	}
	if view.DataRoot != cfg.Library.DataRoot {
		t.Fatalf("data root = %q", view.DataRoot)
	}
	if !view.NetworkEnabled {
		t.Fatal("network enabled not surfaced")
	}
	if len(view.Bootstrap) != 1 || view.Bootstrap[0] != "/ip4/1.2.3.4/tcp/1/p2p/Qm" {
		t.Fatalf("bootstrap=%v", view.Bootstrap)
	}
}

func TestApplySettingsPersistsAndKeepsDownloaders(t *testing.T) {
	app, dir := newSettingsApp(t)

	err := app.ApplySettings(web.SettingsPayload{IntervalMinutes: 45, DataRoot: dir})
	if err != nil {
		t.Fatal(err)
	}

	path := app.CfgPath()
	loaded, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Schedule.Interval != config.Duration(45*time.Minute) {
		t.Fatalf("interval=%s", time.Duration(loaded.Schedule.Interval))
	}
	if loaded.Library.DataRoot != dir {
		t.Fatalf("data root=%q", loaded.Library.DataRoot)
	}
	if len(loaded.Downloaders) != 1 || loaded.Downloaders[0].Type != "qbittorrent" {
		t.Fatalf("downloaders mutated: %+v", loaded.Downloaders)
	}
	if len(loaded.Sites) != 0 {
		t.Fatalf("sites mutated: %+v", loaded.Sites)
	}
	view := app.CurrentConfig()
	if view.IntervalMinutes != 45 || view.DataRoot != dir {
		t.Fatalf("in-memory view stale: %+v", view)
	}
}

func TestApplySettingsTogglesNetwork(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	base, err := wizardTestConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	base.Network.Enabled = true
	base.Network.MaxQueryPeers = 10
	if err := config.Save(path, base); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(filepath.Join(dir, "sp.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	app := NewAppWithComponents(base, path, discardLogger(), st, nil, nil)

	off := false
	if err := app.ApplySettings(web.SettingsPayload{NetworkEnabled: &off}); err != nil {
		t.Fatal(err)
	}
	loaded, lerr := config.Load(path)
	if lerr != nil {
		t.Fatal(lerr)
	}
	if loaded.Network.Enabled {
		t.Fatal("network still enabled on disk")
	}
	if app.Cfg().Network.Enabled {
		t.Fatal("network still enabled in memory")
	}

	on := true
	if err := app.ApplySettings(web.SettingsPayload{NetworkEnabled: &on}); err != nil {
		t.Fatal(err)
	}
	reloaded, rerr := config.Load(path)
	if rerr != nil {
		t.Fatal(rerr)
	}
	if !reloaded.Network.Enabled {
		t.Fatal("network not re-enabled on disk")
	}
}

func TestApplySettingsFailureLeavesMemoryAndDiskClean(t *testing.T) {
	app, _ := newSettingsApp(t)
	on := true
	if err := app.ApplySettings(web.SettingsPayload{IntervalMinutes: 20, DataRoot: "/elsewhere", NetworkEnabled: &on}); err == nil {
		t.Fatal("expected validate failure")
	}
	cfg := app.Cfg()
	if cfg.Network.Enabled {
		t.Fatal("in-memory cfg poisoned by network flag")
	}
	if cfg.Schedule.Interval != config.Duration(time.Hour) {
		t.Fatalf("in-memory interval mutated: %s", time.Duration(cfg.Schedule.Interval))
	}
	if cfg.Library.DataRoot == "/elsewhere" {
		t.Fatal("in-memory data root mutated")
	}
	after, err := config.Load(app.CfgPath())
	if err != nil {
		t.Fatal(err)
	}
	if after.Network.Enabled || after.Schedule.Interval != config.Duration(time.Hour) {
		t.Fatalf("disk cfg diverged: %+v", after)
	}
}
