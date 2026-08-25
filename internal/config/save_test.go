package config_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/seedpilot/seedpilot/internal/config"
)

func TestSaveRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.yaml")
	in := &config.Config{}
	in.Node.Name = "saved-node"
	in.Schedule.Interval = config.Duration(90 * time.Minute)
	in.Downloaders = []config.DownloaderConfig{{Type: "transmission", URL: "http://x:9091"}}
	if err := config.Save(path, in); err != nil {
		t.Fatal(err)
	}
	out, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if out.Node.Name != "saved-node" || time.Duration(out.Schedule.Interval) != 90*time.Minute || out.Downloaders[0].Type != "transmission" {
		t.Fatalf("round trip mismatch: %+v", out)
	}
}

func TestSaveBadDir(t *testing.T) {
	if err := config.Save(filepath.Join(t.TempDir(), "no", "such", "c.yaml"), &config.Config{}); err == nil {
		t.Fatal("expected error")
	}
}
