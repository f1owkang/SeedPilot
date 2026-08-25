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
	var r net.Record
	for i := range r.HashA {
		r.HashA[i] = byte(i)
	}
	for i := range r.HashB {
		r.HashB[i] = byte(255 - i)
	}
	r.Size = 123456789
	r.Title = "Some.Release.2026.1080p-GROUP"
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
	var empty net.Record
	if err := empty.Validate(); err == nil {
		t.Fatal("all-zero hashes accepted")
	}
}
