package net

import (
	"context"
	"fmt"
)

type RecordResolver interface {
	AllRecords(ctx context.Context) ([]Record, error)
}

func HandleQuery(ctx context.Context, req *QueryRequest, sk *ServerKey, resolver RecordResolver) (*QueryResponse, error) {
	records, err := resolver.AllRecords(ctx)
	if err != nil {
		return nil, fmt.Errorf("resolve records: %w", err)
	}
	blobs := make([][]byte, 0, 2*len(records))
	for _, r := range records {
		ta := sk.Token(r.HashA[:])
		if blob, err := Seal(DeriveKEK(ta), EncodeCanonical(r)); err == nil {
			blobs = append(blobs, blob)
		}
		tb := sk.Token(r.HashB[:])
		if blob, err := Seal(DeriveKEK(tb), EncodeCanonical(r)); err == nil {
			blobs = append(blobs, blob)
		}
	}
	groups := make([]MatchedGroup, 0, len(req.Elements))
	for i, el := range req.Elements {
		e, err := sk.Apply(el)
		if err != nil {
			return nil, fmt.Errorf("apply element %d: %w", i, err)
		}
		groups = append(groups, MatchedGroup{Echo: e, Payload: blobs})
	}
	resp := &QueryResponse{}
	for _, g := range groups {
		if len(g.Payload) > 0 {
			resp.Groups = append(resp.Groups, g)
		}
	}
	return resp, nil
}

func ExecuteQueryDecoded(ctx context.Context, resp *QueryResponse, bk *BlindingKey) ([]Record, error) {
	var out []Record
	for _, g := range resp.Groups {
		kekPoint, err := bk.Unblind(g.Echo)
		if err != nil {
			continue
		}
		kek := DeriveKEK(kekPoint)
		for _, blob := range g.Payload {
			plain, err := Open(kek, blob)
			if err != nil {
				continue
			}
			r, err := DecodeCanonical(plain)
			if err != nil {
				continue
			}
			out = append(out, r)
		}
	}
	return out, nil
}

func EncodeCanonical(r Record) []byte { return r.Canonical() }

func DecodeCanonical(src []byte) (Record, error) {
	var r Record
	off := 0
	readField := func() ([]byte, error) {
		n, noff, err := readU32(src, off)
		if err != nil {
			return nil, err
		}
		off = noff
		if off+int(n) > len(src) {
			return nil, fmt.Errorf("field overruns buffer")
		}
		f := make([]byte, n)
		copy(f, src[off:off+int(n)])
		off += int(n)
		return f, nil
	}
	fa, err := readField()
	if err != nil {
		return r, err
	}
	fb, err := readField()
	if err != nil {
		return r, err
	}
	fs, err := readField()
	if err != nil {
		return r, err
	}
	ft, err := readField()
	if err != nil {
		return r, err
	}
	if len(fa) != 32 || len(fb) != 32 || len(fs) != 8 {
		return r, fmt.Errorf("canonical field length mismatch")
	}
	copy(r.HashA[:], fa)
	copy(r.HashB[:], fb)
	r.Size = le64(fs)
	r.Title = string(ft)
	if off != len(src) {
		return r, fmt.Errorf("%d trailing canonical bytes", len(src)-off)
	}
	return r, nil
}

func le64(b []byte) uint64 {
	var v uint64
	for i := 7; i >= 0; i-- {
		v = v<<8 | uint64(b[i])
	}
	return v
}
