package net_test

import (
	"bytes"
	"crypto/rand"
	"testing"

	net "github.com/seedpilot/seedpilot/internal/net"
)

func TestBlindApplyUnblindEqualsToken(t *testing.T) {
	bk, err := net.NewBlindingKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	sk, err := net.NewServerKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	element := []byte("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	blinded := bk.Blind(element)
	applied, err := sk.Apply(blinded)
	if err != nil {
		t.Fatal(err)
	}
	unblinded, err := bk.Unblind(applied)
	if err != nil {
		t.Fatal(err)
	}
	token := sk.Token(element)
	if !bytes.Equal(unblinded, token) {
		t.Fatalf("unblinded %x != token %x", unblinded, token)
	}
	if !bytes.Equal(net.DeriveKEK(unblinded), net.DeriveKEK(token)) {
		t.Fatal("KEK mismatch")
	}
}

func TestBlindingIsRandomizedPerKey(t *testing.T) {
	element := []byte("bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")
	bk1, _ := net.NewBlindingKey(rand.Reader)
	bk2, _ := net.NewBlindingKey(rand.Reader)
	if bytes.Equal(bk1.Blind(element), bk2.Blind(element)) {
		t.Fatal("different blinding keys produced identical blindings")
	}
}

func TestSealOpenRoundtrip(t *testing.T) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	plaintext := []byte("secret record payload")
	blob, err := net.Seal(key, plaintext)
	if err != nil {
		t.Fatal(err)
	}
	got, err := net.Open(key, blob)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, plaintext) {
		t.Fatalf("open = %q", got)
	}
}

func TestOpenWithWrongKeyFails(t *testing.T) {
	key := make([]byte, 32)
	wrong := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	if _, err := rand.Read(wrong); err != nil {
		t.Fatal(err)
	}
	blob, _ := net.Seal(key, []byte("data"))
	if _, err := net.Open(wrong, blob); err == nil {
		t.Fatal("opened with wrong key")
	}
}

func TestPointEncodingRoundtrip(t *testing.T) {
	bk, _ := net.NewBlindingKey(rand.Reader)
	p := bk.Blind([]byte("point-encoding-check"))
	if len(p) != 33 {
		t.Fatalf("point length = %d", len(p))
	}
	x, y, err := net.Decompress(p)
	if err != nil {
		t.Fatal(err)
	}
	re := net.Compress(x, y)
	if !bytes.Equal(p, re) {
		t.Fatal("compress/decompress not stable")
	}
}
