package net_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"testing"
	"time"

	net "github.com/seedpilot/seedpilot/internal/net"
)

func TestProviderMatchesViaLiveNode(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	kp, records := setupServerRecords(t, 2)
	sk, err := net.NewServerKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	server := startNode(t, ctx, sk, memResolver{records})
	client := startNode(t, ctx, sk, memResolver{nil})
	if err := client.Connect(ctx, server.AddrStrings()); err != nil {
		t.Fatal(err)
	}
	p := net.NewProvider(client, sk, memResolver{nil}, []ed25519.PublicKey{kp.Public}, 1, quietLogger())
	hashes := [][]byte{records[0].HashA, records[1].HashB}
	got, err := p.Match(ctx, hashes)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) < 2 {
		t.Fatalf("matches = %d", len(got))
	}
	for _, r := range got {
		if !r.Verify(kp.Public) {
			t.Fatalf("untrusted record returned: %+v", r)
		}
	}
}

func TestProviderRejectsUntrustedSignature(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, records := setupServerRecords(t, 2)
	sk, err := net.NewServerKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	server := startNode(t, ctx, sk, memResolver{records})
	client := startNode(t, ctx, sk, memResolver{nil})
	if err := client.Connect(ctx, server.AddrStrings()); err != nil {
		t.Fatal(err)
	}
	rogue := mustKeyPair(t)
	p := net.NewProvider(client, sk, memResolver{nil}, []ed25519.PublicKey{rogue.Public}, 1, quietLogger())
	hashes := [][]byte{records[0].HashA, records[1].HashB}
	got, err := p.Match(ctx, hashes)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("expected zero trusted matches, got %d", len(got))
	}
}

func TestProviderNoPeersReturnsNil(t *testing.T) {
	ctx := context.Background()
	sk, err := net.NewServerKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	lonely := startNode(t, ctx, sk, memResolver{nil})
	p := net.NewProvider(lonely, sk, memResolver{nil}, nil, 3, quietLogger())
	got, err := p.Match(ctx, [][]byte{{1}})
	if err != nil || got != nil {
		t.Fatalf("got=%+v err=%v", got, err)
	}
}

func TestProviderMatchEmptyHashesReturnsNil(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	kp, records := setupServerRecords(t, 1)
	sk, err := net.NewServerKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	server := startNode(t, ctx, sk, memResolver{records})
	client := startNode(t, ctx, sk, memResolver{nil})
	if err := client.Connect(ctx, server.AddrStrings()); err != nil {
		t.Fatal(err)
	}
	p := net.NewProvider(client, sk, memResolver{nil}, []ed25519.PublicKey{kp.Public}, 3, quietLogger())
	got, err := p.Match(ctx, nil)
	if err != nil {
		t.Fatalf("empty set must not error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("empty set must return zero records, got %+v", got)
	}
}

func TestProviderName(t *testing.T) {
	p := net.NewProvider(nil, nil, nil, nil, 0, quietLogger())
	if p.Name() != "psi" {
		t.Fatalf("name = %q", p.Name())
	}
}
