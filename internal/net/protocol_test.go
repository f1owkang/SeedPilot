package net_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"testing"

	net "github.com/seedpilot/seedpilot/internal/net"
)

type memResolver struct{ records []net.Record }

func (m memResolver) AllRecords(ctx context.Context) ([]net.Record, error) {
	return m.records, nil
}

func setupServerRecords(t *testing.T, count int) (net.KeyPair, []net.Record) {
	t.Helper()
	kp := mustKeyPair(t)
	out := make([]net.Record, 0, count)
	for i := 0; i < count; i++ {
		r := sampleRecord()
		r.HashA[0] = byte(i + 1)
		r.HashB[31] = byte(i + 200)
		r.Size = uint64(i + 1)
		r.Title = fmt.Sprintf("release-%d", i)
		r.Sign(kp.Private)
		if err := r.Validate(); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	return kp, out
}

func elementBytes(prefix byte) []byte {
	b := make([]byte, 32)
	b[0] = prefix
	return b
}

func TestProtocolEndToEnd(t *testing.T) {
	kp, records := setupServerRecords(t, 3)
	for _, r := range records {
		if !r.Verify(kp.Public) {
			t.Fatal("server fixture record signature invalid")
		}
	}
	sk, _ := net.NewServerKey(rand.Reader)
	bk, _ := net.NewBlindingKey(rand.Reader)

	hitA := records[0].HashA[:]
	hitB := records[1].HashB[:]
	miss := elementBytes(250)
	clientSet := [][]byte{hitA, hitB, miss}

	var elements []net.Point
	for _, el := range clientSet {
		elements = append(elements, bk.Blind(el))
	}

	resp, err := net.HandleQuery(context.Background(), &net.QueryRequest{Elements: elements}, sk, memResolver{records})
	if err != nil {
		t.Fatal(err)
	}

	wireResp := resp.Encode()
	decoded, err := net.DecodeQueryResponse(wireResp)
	if err != nil {
		t.Fatal(err)
	}

	recs, err := net.ExecuteQueryDecoded(context.Background(), decoded, bk)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 2 {
		t.Fatalf("expected exactly 2 decrypted records, got %d", len(recs))
	}
	expected := map[string]net.Record{
		records[0].Title: records[0],
		records[1].Title: records[1],
	}
	for _, r := range recs {
		want, ok := expected[r.Title]
		if !ok {
			t.Fatalf("non-matching record decrypted — privacy violation: %+v", r)
		}
		if r.Size != want.Size || r.HashA != want.HashA || r.HashB != want.HashB {
			t.Fatalf("decrypted record corrupted: got %+v, want %+v", r, want)
		}
	}
}

func TestRequestEncodeDecode(t *testing.T) {
	bk, _ := net.NewBlindingKey(rand.Reader)
	req := &net.QueryRequest{Elements: []net.Point{bk.Blind([]byte("x")), bk.Blind([]byte("y"))}}
	src := req.Encode()
	got, err := net.DecodeQueryRequest(src)
	if err != nil || len(got.Elements) != 2 {
		t.Fatalf("decode: %v", err)
	}
	for i := range req.Elements {
		if !bytes.Equal(req.Elements[i], got.Elements[i]) {
			t.Fatal("element mismatch")
		}
	}
}

func TestDecodeGarbageErrors(t *testing.T) {
	if _, err := net.DecodeQueryRequest([]byte{0xff, 0xff}); err == nil {
		t.Fatal("expected error")
	}
	if _, err := net.DecodeQueryResponse([]byte{}); err == nil {
		t.Fatal("expected error")
	}
}
