package store_test

import (
	"path/filepath"
	"testing"

	"github.com/seedpilot/seedpilot/internal/store"
)

func TestOpenMemory(t *testing.T) {
	s, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer s.Close()
}

func TestOpenFileAndMigrateIdempotently(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sp.db")
	s, err := store.Open(path)
	if err != nil {
		t.Fatalf("first open: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	s2, err := store.Open(path)
	if err != nil {
		t.Fatalf("second open (migration must be idempotent): %v", err)
	}
	defer s2.Close()
}

func TestOpenBadPath(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing-dir", "x.db")
	if _, err := store.Open(missing); err == nil {
		t.Fatal("expected error for nonexistent parent directory")
	}
}
