package net

import (
	"context"
	"fmt"
)

type RecordResolver interface {
	AllRecords(ctx context.Context) ([]Record, error)
}

func HandleQueryPhase1(req *QueryRequest, sk *ServerKey) (*PointList, error) {
	out := &PointList{Points: make([]Point, 0, len(req.Elements))}
	for i, el := range req.Elements {
		e, err := sk.Apply(el)
		if err != nil {
			return nil, fmt.Errorf("apply element %d: %w", i, err)
		}
		out.Points = append(out.Points, e)
	}
	return out, nil
}

func HandleQueryPhase2(tokens *PointList, sk *ServerKey, resolver RecordResolver) (*QueryResponse, error) {
	records, err := resolver.AllRecords(context.Background())
	if err != nil {
		return nil, fmt.Errorf("resolve records: %w", err)
	}
	tokenIndex := make(map[string]int, len(tokens.Points))
	for j, t := range tokens.Points {
		tokenIndex[string(t)] = j
	}
	groups := make(map[int]*MatchedGroup)
	addSealed := func(token Point, r Record) {
		idx, ok := tokenIndex[string(token)]
		if !ok {
			return
		}
		g, ok := groups[idx]
		if !ok {
			g = &MatchedGroup{Echo: tokens.Points[idx]}
			groups[idx] = g
		}
		if blob, err := Seal(DeriveKEK(token), r.Marshal()); err == nil {
			g.Payload = append(g.Payload, blob)
		}
	}
	for _, r := range records {
		addSealed(sk.Token(r.HashA[:]), r)
		addSealed(sk.Token(r.HashB[:]), r)
	}
	resp := &QueryResponse{}
	for _, g := range groups {
		if len(g.Payload) > 0 {
			resp.Groups = append(resp.Groups, *g)
		}
	}
	return resp, nil
}

func ExecuteQueryDecoded(ctx context.Context, tokens []Point, resp *QueryResponse) ([]Record, error) {
	kekByToken := make(map[string][]byte, len(tokens))
	for _, t := range tokens {
		kekByToken[string(t)] = DeriveKEK(t)
	}
	var out []Record
	for _, g := range resp.Groups {
		kek, ok := kekByToken[string(g.Echo)]
		if !ok {
			continue
		}
		for _, blob := range g.Payload {
			plain, err := Open(kek, blob)
			if err != nil {
				continue
			}
			r, err := UnmarshalRecord(plain)
			if err != nil {
				continue
			}
			out = append(out, r)
		}
	}
	return out, nil
}

func EncodeCanonical(r Record) []byte { return r.Canonical() }

func (r Record) Marshal() []byte {
	return append(r.Canonical(), r.Sig[:]...)
}

func UnmarshalRecord(src []byte) (Record, error) {
	if len(src) < 64 {
		return Record{}, fmt.Errorf("marshal form too short")
	}
	split := len(src) - 64
	r, err := DecodeCanonical(src[:split])
	if err != nil {
		return r, err
	}
	copy(r.Sig[:], src[split:])
	return r, nil
}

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
