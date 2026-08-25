package net_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"io"
	"log/slog"
	"testing"
	"time"

	net "github.com/seedpilot/seedpilot/internal/net"
)

func quietLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func startNode(t *testing.T, ctx context.Context, sk *net.ServerKey, resolver net.RecordResolver) *net.Node {
	t.Helper()
	priv, err := net.LoadOrCreateIdentity(t.TempDir() + "/id.key")
	if err != nil {
		t.Fatal(err)
	}
	node, err := net.NewNode(ctx, net.NodeConfig{
		ListenAddrs:   []string{"/ip4/127.0.0.1/tcp/0"},
		Topic:         "seedpilot-test/v1",
		MaxQueryPeers: 1,
	}, priv, sk, resolver, quietLogger())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = node.Close() })
	return node
}

func TestTwoNodesPSIQueryOverTCP(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	_, records := setupServerRecords(t, 3)
	sk, err := net.NewServerKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	server := startNode(t, ctx, sk, memResolver{records})
	client := startNode(t, ctx, sk, memResolver{nil})

	if err := client.Connect(ctx, server.AddrStrings()); err != nil {
		t.Fatal(err)
	}

	rawElements := [][]byte{
		append([]byte(nil), records[0].HashA[:]...),
		append([]byte(nil), records[1].HashB[:]...),
		elementBytes(250),
	}
	resp, tokens, err := client.QueryPeer(ctx, server.ID(), rawElements)
	if err != nil {
		t.Fatal(err)
	}
	recs, err := net.ExecuteQueryDecoded(ctx, tokens, resp)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) < 2 {
		t.Fatalf("matched %d records over wire", len(recs))
	}
}

func TestGossipPropagatesRecordBetweenNodes(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	sk, _ := net.NewServerKey(rand.Reader)
	kp := mustKeyPair(t)
	r := sampleRecord()
	r.Sign(kp.Private)

	a := startNode(t, ctx, sk, memResolver{records: nil})
	b := startNode(t, ctx, sk, memResolver{records: nil})
	if err := b.Connect(ctx, a.AddrStrings()); err != nil {
		t.Fatal(err)
	}

	received := make(chan net.Record, 8)
	b.StartGossip(ctx, func(_ context.Context, rec net.Record) {
		select {
		case received <- rec:
		default:
		}
	})
	time.Sleep(500 * time.Millisecond)
	if err := a.PublishRecord(ctx, r); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-received:
		if !bytes.Equal(got.HashA, r.HashA) || got.Title != r.Title {
			t.Fatalf("record mismatch: %+v", got)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("gossip delivery timeout")
	}
}

func TestLoadOrCreateIdentityStable(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/id.key"
	k1, err := net.LoadOrCreateIdentity(path)
	if err != nil {
		t.Fatal(err)
	}
	k2, err := net.LoadOrCreateIdentity(path)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := k1.Raw()
	b, _ := k2.Raw()
	if !bytes.Equal(a, b) {
		t.Fatal("identity not stable across loads")
	}
}
