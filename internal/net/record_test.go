package net_test

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"testing"

	net "github.com/seedpilot/seedpilot/internal/net"
)

func mustKeyPair(t *testing.T) net.KeyPair {
	t.Helper()
	kp, err := net.GenerateKeyPair(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return kp
}

func sampleRecord() net.Record {
	r := net.Record{
		HashA: make([]byte, 32),
		HashB: make([]byte, 32),
		Size:  123456789,
		Title: "Some.Release.2026.1080p-GROUP",
	}
	for i := range r.HashA {
		r.HashA[i] = byte(i)
	}
	for i := range r.HashB {
		r.HashB[i] = byte(255 - i)
	}
	return r
}

func TestSignAndVerify(t *testing.T) {
	kp := mustKeyPair(t)
	r := sampleRecord()
	r.Sign(kp.Private)
	if !r.Verify(kp.Public) {
		t.Fatal("valid signature failed verification")
	}
}

func TestVerifyRejectsTampering(t *testing.T) {
	kp := mustKeyPair(t)
	r := sampleRecord()
	r.Sign(kp.Private)
	r.Title += "x"
	if r.Verify(kp.Public) {
		t.Fatal("tampered record verified")
	}
	wrong := mustKeyPair(t)
	r.Title = sampleRecord().Title
	if r.Verify(wrong.Public) {
		t.Fatal("wrong key verified")
	}
}

func TestCanonicalDeterministicAndExcludesSig(t *testing.T) {
	a := sampleRecord()
	b := sampleRecord()
	if !bytes.Equal(a.Canonical(), b.Canonical()) {
		t.Fatal("canonical not deterministic")
	}
	kp := mustKeyPair(t)
	a.Sig = [64]byte(ed25519.Sign(kp.Private, a.Canonical()))
	if !bytes.Equal(a.Canonical(), b.Canonical()) {
		t.Fatal("canonical must exclude signature")
	}
}

func TestValidate(t *testing.T) {
	r := sampleRecord()
	if err := r.Validate(); err != nil {
		t.Fatalf("valid record rejected: %v", err)
	}
	same := r
	same.HashB = same.HashA
	if err := same.Validate(); err == nil {
		t.Fatal("equal hashes accepted")
	}
	noA := r
	noA.HashA = nil
	if err := noA.Validate(); err == nil {
		t.Fatal("empty HashA accepted")
	}
	noB := r
	noB.HashB = nil
	if err := noB.Validate(); err == nil {
		t.Fatal("empty HashB accepted")
	}
	v1 := net.Record{HashA: bytes.Repeat([]byte{0x11}, 20), HashB: bytes.Repeat([]byte{0x22}, 20)}
	if err := v1.Validate(); err != nil {
		t.Fatalf("twenty-byte hashes rejected: %v", err)
	}
}

func TestVariableLengthHashesSurviveMarshalRoundTrip(t *testing.T) {
	kp := mustKeyPair(t)
	r := net.Record{
		HashA: []byte("0123456789abcdef0123"),
		HashB: bytes.Repeat([]byte{0xfe}, 64),
		Size:  9,
		Title: "v1.and.future.v2",
	}
	r.Sign(kp.Private)
	got, err := net.UnmarshalRecord(r.Marshal())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.HashA, r.HashA) || !bytes.Equal(got.HashB, r.HashB) {
		t.Fatal("hash mismatch after round trip")
	}
	if got.Size != r.Size || got.Title != r.Title {
		t.Fatal("fields corrupted in round trip")
	}
	if !got.Verify(kp.Public) {
		t.Fatal("signature invalid after round trip")
	}
}
