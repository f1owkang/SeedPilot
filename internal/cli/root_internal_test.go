package cli

import (
	"bytes"
	"crypto/ed25519"
	"strings"
	"testing"

	"github.com/seedpilot/seedpilot/internal/store"
)

func TestRecordFromMappingAcceptsVariableLengthHashes(t *testing.T) {
	r, err := recordFromMapping(store.MappingRecord{
		HashA:     strings.Repeat("ab", 20),
		HashB:     strings.Repeat("cd", 20),
		SizeBytes: 5,
		Title:     "T",
		Sig:       make([]byte, ed25519.SignatureSize),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.HashA) != 20 || len(r.HashB) != 20 || r.Title != "T" || r.Size != 5 {
		t.Fatalf("unexpected record: %+v", r)
	}
	if !bytes.Equal(r.Sig[:], make([]byte, ed25519.SignatureSize)) {
		t.Fatal("signature not restored")
	}
}

func TestRecordFromMappingSkipsShortHash(t *testing.T) {
	if _, err := recordFromMapping(store.MappingRecord{HashA: strings.Repeat("ab", 10), HashB: strings.Repeat("cd", 20)}); err == nil {
		t.Fatal("expected short HashA row to be skipped")
	}
	if _, err := recordFromMapping(store.MappingRecord{HashA: strings.Repeat("ab", 20), HashB: strings.Repeat("cd", 10)}); err == nil {
		t.Fatal("expected short HashB row to be skipped")
	}
}

func TestRecordFromMappingSkipsUndecodableHash(t *testing.T) {
	if _, err := recordFromMapping(store.MappingRecord{HashA: "zznothex", HashB: strings.Repeat("cd", 20)}); err == nil {
		t.Fatal("expected undecodable HashA row to be skipped")
	}
}

func TestRecordFromMappingSkipsShortSig(t *testing.T) {
	if _, err := recordFromMapping(store.MappingRecord{
		HashA: strings.Repeat("ab", 20),
		HashB: strings.Repeat("cd", 20),
		Sig:   make([]byte, ed25519.SignatureSize-1),
	}); err == nil {
		t.Fatal("expected short sig row to be skipped")
	}
}
