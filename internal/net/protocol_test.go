package net_test

import (
	"bytes"
	"context"
	"crypto/rand"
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
	sk, _ := net.NewServerKey(rand.Reader)
	bk, _ := net.NewBlindingKey(rand.Reader)

	hitA := append([]byte(nil), records[0].HashA[:]...)
	hitB := append([]byte(nil), records[1].HashB[:]...)
	miss := elementBytes(250)
	clientSet := [][]byte{hitA, hitB, miss}

	var elements []net.Point
	for _, el := range clientSet {
		elements = append(elements, bk.Blind(el))
	}

	echoes, err := net.HandleQueryPhase1(&net.QueryRequest{Elements: elements}, sk)
	if err != nil {
		t.Fatal(err)
	}
	if len(echoes.Points) != 3 {
		t.Fatalf("echo count = %d", len(echoes.Points))
	}

	tokens := &net.PointList{}
	for _, e := range echoes.Points {
		u, err := bk.Unblind(e)
		if err != nil {
			t.Fatal(err)
		}
		tokens.Points = append(tokens.Points, u)
	}

	resp, err := net.HandleQueryPhase2(tokens, sk, memResolver{records})
	if err != nil {
		t.Fatal(err)
	}

	wireResp := resp.Encode()
	decoded, err := net.DecodeQueryResponse(wireResp)
	if err != nil {
		t.Fatal(err)
	}

	recs, err := net.ExecuteQueryDecoded(context.Background(), tokens.Points, decoded)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) < 2 {
		t.Fatalf("expected >=2 decrypted records, got %d", len(recs))
	}
	fixtures := map[string]net.Record{}
	for _, r := range records {
		fixtures[string(r.HashA[:])+string(r.HashB[:])] = r
	}
	seen := map[string]bool{}
	for _, r := range recs {
		want, ok := fixtures[string(r.HashA[:])+string(r.HashB[:])]
		if !ok {
			t.Fatalf("decrypted unknown record — privacy violation: %+v", r)
		}
		if r.Size != want.Size || r.Title != want.Title {
			t.Fatalf("decrypted record corrupted: got %+v, want %+v", r, want)
		}
		if !r.Verify(kp.Public) {
			t.Fatal("decrypted record failed signature verification")
		}
		key := string(r.HashA[:]) + string(r.HashB[:])
		if seen[key] {
			t.Fatal("duplicate record decrypted")
		}
		seen[key] = true
	}
	if !seen[string(records[0].HashA[:])+string(records[0].HashB[:])] ||
		!seen[string(records[1].HashA[:])+string(records[1].HashB[:])] {
		t.Fatal("missing expected matches")
	}
	missKey := string(records[2].HashA[:]) + string(records[2].HashB[:])
	if seen[missKey] {
		t.Fatal("non-matching record decrypted — privacy violation")
	}
}

func TestProtocolEndToEndSupportsTwentyByteHashes(t *testing.T) {
	kp := mustKeyPair(t)
	r := net.Record{
		HashA: []byte("0123456789abcdef0123"),
		HashB: []byte("fedcba98765432109876"),
		Size:  7,
		Title: "v1-only-release",
	}
	r.Sign(kp.Private)
	sk, _ := net.NewServerKey(rand.Reader)
	bk, _ := net.NewBlindingKey(rand.Reader)

	echoes, err := net.HandleQueryPhase1(&net.QueryRequest{Elements: []net.Point{bk.Blind(r.HashA)}}, sk)
	if err != nil {
		t.Fatal(err)
	}
	tokens := &net.PointList{}
	for _, e := range echoes.Points {
		u, err := bk.Unblind(e)
		if err != nil {
			t.Fatal(err)
		}
		tokens.Points = append(tokens.Points, u)
	}

	resp, err := net.HandleQueryPhase2(tokens, sk, memResolver{[]net.Record{r}})
	if err != nil {
		t.Fatal(err)
	}
	recs, err := net.ExecuteQueryDecoded(context.Background(), tokens.Points, resp)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 1 {
		t.Fatalf("expected 1 decrypted record, got %d", len(recs))
	}
	if !bytes.Equal(recs[0].HashA, r.HashA) || !bytes.Equal(recs[0].HashB, r.HashB) {
		t.Fatal("twenty-byte hashes corrupted over the wire")
	}
	if !recs[0].Verify(kp.Public) {
		t.Fatal("decrypted record failed signature verification")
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

func TestPointListEncodeDecode(t *testing.T) {
	bk, _ := net.NewBlindingKey(rand.Reader)
	pl := &net.PointList{Points: []net.Point{bk.Blind([]byte("a")), bk.Blind([]byte("b"))}}
	src := pl.Encode()
	got, err := net.DecodePointList(src)
	if err != nil || len(got.Points) != 2 {
		t.Fatalf("decode: %v", err)
	}
	for i := range pl.Points {
		if !bytes.Equal(pl.Points[i], got.Points[i]) {
			t.Fatal("point mismatch")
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
