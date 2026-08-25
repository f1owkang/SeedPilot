package cli_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/seedpilot/seedpilot/internal/cli"
)

func TestVersionCommandPrintsVersion(t *testing.T) {
	var out bytes.Buffer
	root := cli.NewRootCmd()
	root.SetOut(&out)
	root.SetArgs([]string{"version"})
	if err := root.Execute(); err != nil {
		t.Fatalf("execute version: %v", err)
	}
	if !strings.Contains(out.String(), "seedpilot dev") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}

func TestVersionOutputContainsCommit(t *testing.T) {
	var out bytes.Buffer
	root := cli.NewRootCmd()
	root.SetOut(&out)
	root.SetArgs([]string{"version"})
	if err := root.Execute(); err != nil {
		t.Fatalf("execute version: %v", err)
	}
	if !strings.Contains(out.String(), "(none)") {
		t.Fatalf("commit missing in output: %q", out.String())
	}
}

func deadDownloaderServer(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func writeTempConfig(t *testing.T, dir string) string {
	t.Helper()
	content := "node:\n  name: cli-test\nschedule:\n  interval: 1h\ndownloaders:\n  - type: qbittorrent\n    url: " + deadDownloaderServer(t) + "\n"
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestConfigValidateOk(t *testing.T) {
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	root := cli.NewRootCmd()
	root.SetOut(&out)
	root.SetErr(&errOut)
	root.SetArgs([]string{"--config", writeTempConfig(t, dir), "config", "validate"})
	if err := root.Execute(); err != nil {
		t.Fatalf("validate failed: %v (%s)", err, errOut.String())
	}
	if !strings.Contains(out.String(), "config ok") {
		t.Fatalf("output = %q", out.String())
	}
}

func TestConfigValidateFailureExitsWithError(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.yaml")
	os.WriteFile(bad, []byte("downloaders:\n  - type: nope\n    url: x\n"), 0o600)
	root := cli.NewRootCmd()
	root.SetArgs([]string{"--config", bad, "config", "validate"})
	if err := root.Execute(); err == nil {
		t.Fatal("expected error")
	}
}

func TestRunReportsPipelineSummary(t *testing.T) {
	t.Setenv("SEEDPILOT_DB", filepath.Join(t.TempDir(), "sp.db"))
	dir := t.TempDir()
	var out bytes.Buffer
	root := cli.NewRootCmd()
	root.SetOut(&out)
	root.SetArgs([]string{"--config", writeTempConfig(t, dir), "run"})
	if err := root.Execute(); err != nil {
		t.Fatalf("run: %v", err)
	}
	s := out.String()
	if !strings.Contains(s, "downloaders=1") || !strings.Contains(s, "pushed=0") {
		t.Fatalf("summary incomplete: %q", s)
	}
}

func TestRunSummarizesCountsAcrossDownloaders(t *testing.T) {
	t.Setenv("SEEDPILOT_DB", filepath.Join(t.TempDir(), "sp.db"))
	dir := t.TempDir()
	urlA := deadDownloaderServer(t)
	urlB := deadDownloaderServer(t)
	content := "schedule:\n  interval: 1h\ndownloaders:\n  - type: qbittorrent\n    url: " + urlA + "\n  - type: transmission\n    url: " + urlB + "\n"
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	root := cli.NewRootCmd()
	root.SetOut(&out)
	root.SetArgs([]string{"--config", path, "run"})
	if err := root.Execute(); err != nil {
		t.Fatalf("run: %v", err)
	}
	s := out.String()
	if !strings.Contains(s, "downloaders=2") || !strings.Contains(s, "failed=2") {
		t.Fatalf("summary incomplete: %q", s)
	}
}

func TestServeRunsPipelineOnce(t *testing.T) {
	t.Setenv("SEEDPILOT_DB", filepath.Join(t.TempDir(), "sp.db"))
	dir := t.TempDir()
	var out bytes.Buffer
	root := cli.NewRootCmd()
	root.SetOut(&out)
	root.SetArgs([]string{"--config", writeTempConfig(t, dir), "serve"})
	if err := root.Execute(); err != nil {
		t.Fatalf("serve: %v", err)
	}
	s := out.String()
	if !strings.Contains(s, "downloaders=1") || !strings.Contains(s, "pushed=0") {
		t.Fatalf("serve did not run pipeline: %q", s)
	}
}
