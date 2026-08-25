package logging_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/seedpilot/seedpilot/internal/logging"
)

func TestNewInfoLevelSuppressesDebug(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New("info", &buf)
	logger.Debug("hidden")
	logger.Info("visible", "k", "v")
	out := buf.String()
	if strings.Contains(out, "hidden") {
		t.Fatalf("debug leaked at info level: %q", out)
	}
	if !strings.Contains(out, "visible") || !strings.Contains(out, "k=v") {
		t.Fatalf("info record malformed: %q", out)
	}
}

func TestNewDebugLevelShowsDebug(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New("debug", &buf)
	logger.Debug("shown")
	if !strings.Contains(buf.String(), "shown") {
		t.Fatalf("debug suppressed at debug level: %q", buf.String())
	}
	if logger.Enabled(nil, slog.LevelDebug) != true {
		t.Fatal("Enabled(Debug) should be true at debug level")
	}
}

func TestNewInvalidLevelFallsBackToInfo(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New("bogus", &buf)
	logger.Debug("hidden")
	logger.Info("visible")
	if strings.Contains(buf.String(), "hidden") {
		t.Fatal("invalid level must fall back to info")
	}
}
