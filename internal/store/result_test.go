package store_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/seedpilot/seedpilot/internal/store"
)

func TestUpsertAndListRoundtrip(t *testing.T) {
	s, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	ctx := context.Background()
	r := store.ReseedResult{
		InfoHash:    "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		Source:      store.SourceNetwork,
		MatchedHash: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		Title:       "Some.Release.2026.1080p",
		SizeBytes:   1073741824,
		Status:      store.StatusPushed,
		Message:     "ok",
	}
	if err := s.UpsertResult(ctx, r); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if err := s.UpsertResult(ctx, r); err != nil {
		t.Fatalf("idempotent upsert: %v", err)
	}

	got, err := s.ListResults(ctx, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d, want 1 (duplicate must be ignored)", len(got))
	}
	if got[0].Title != r.Title || got[0].Status != store.StatusPushed {
		t.Errorf("roundtrip mismatch: %+v", got[0])
	}
	if got[0].CreatedAt.Before(time.Now().Add(-time.Hour)) {
		t.Errorf("created_at unreasonable: %v", got[0].CreatedAt)
	}
}

func TestUpsertUpdatesStatusOnConflict(t *testing.T) {
	s, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	first := store.ReseedResult{InfoHash: "dddddddddddddddddddddddddddddddd", Source: store.SourceLocal, MatchedHash: "", Status: store.StatusFailed, Message: "add: boom"}
	if err := s.UpsertResult(ctx, first); err != nil {
		t.Fatal(err)
	}
	second := store.ReseedResult{InfoHash: "dddddddddddddddddddddddddddddddd", Source: store.SourceLocal, MatchedHash: "", Status: store.StatusPushed, Message: "ok"}
	if err := s.UpsertResult(ctx, second); err != nil {
		t.Fatal(err)
	}
	got, err := s.ListResults(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Status != store.StatusPushed || got[0].Message != "ok" {
		t.Fatalf("rows = %+v", got)
	}
}

func TestCountByStatus(t *testing.T) {
	s, _ := store.Open(":memory:")
	defer s.Close()
	ctx := context.Background()
	_ = s.UpsertResult(ctx, store.ReseedResult{InfoHash: "c1cccccccccccccccccccccccccccccc", Source: store.SourceLocal, MatchedHash: "", Status: store.StatusMatched})
	_ = s.UpsertResult(ctx, store.ReseedResult{InfoHash: "c2cccccccccccccccccccccccccccccc", Source: store.SourceLocal, MatchedHash: "", Status: store.StatusMatched})
	_ = s.UpsertResult(ctx, store.ReseedResult{InfoHash: "c3cccccccccccccccccccccccccccccc", Source: store.SourceLocal, MatchedHash: "", Status: store.StatusFailed})

	counts, err := s.CountByStatus(ctx)
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	if counts["matched"] != 2 || counts["failed"] != 1 {
		t.Fatalf("counts = %+v", counts)
	}
}

func TestListLimit(t *testing.T) {
	s, _ := store.Open(":memory:")
	defer s.Close()
	ctx := context.Background()
	for i := 0; i < 5; i++ {
		hash := fmt.Sprintf("%032d", i)
		_ = s.UpsertResult(ctx, store.ReseedResult{InfoHash: hash, Source: store.SourceLocal, MatchedHash: "", Status: store.StatusSkipped})
	}
	got, err := s.ListResults(ctx, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}
}
