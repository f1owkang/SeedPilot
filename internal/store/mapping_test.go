package store_test

import (
	"context"
	"testing"

	"github.com/seedpilot/seedpilot/internal/store"
)

func TestUpsertMappingNewThenDuplicate(t *testing.T) {
	s, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	m := store.MappingRecord{
		HashA: "aa", HashB: "bb", SizeBytes: 5, Title: "T",
		Sig: []byte{1, 2, 3},
	}
	isNew, err := s.UpsertMapping(context.Background(), m)
	if err != nil || !isNew {
		t.Fatalf("isNew=%v err=%v", isNew, err)
	}
	isNew, err = s.UpsertMapping(context.Background(), m)
	if err != nil || isNew {
		t.Fatalf("duplicate isNew=%v err=%v", isNew, err)
	}
	n, err := s.CountMappings(context.Background())
	if err != nil || n != 1 {
		t.Fatalf("count=%d err=%v", n, err)
	}
}

func TestListMappingsOrderAndFields(t *testing.T) {
	s, _ := store.Open(":memory:")
	defer s.Close()
	ctx := context.Background()
	_, _ = s.UpsertMapping(ctx, store.MappingRecord{HashA: "m1", HashB: "m2"})
	_, _ = s.UpsertMapping(ctx, store.MappingRecord{HashA: "n1", HashB: "n2", SizeBytes: 9, Title: "NT", Sig: []byte{9}})

	got, err := s.ListMappings(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len=%d", len(got))
	}
	first := got[0]
	if first.HashA != "n1" || first.SizeBytes != 9 || first.Title != "NT" || len(first.Sig) != 1 {
		t.Fatalf("first = %+v", first)
	}
	if first.FirstSeen.IsZero() {
		t.Fatal("first_seen not populated")
	}
}

func TestCountMappingsEmpty(t *testing.T) {
	s, _ := store.Open(":memory:")
	defer s.Close()
	n, err := s.CountMappings(context.Background())
	if err != nil || n != 0 {
		t.Fatalf("n=%d err=%v", n, err)
	}
}
