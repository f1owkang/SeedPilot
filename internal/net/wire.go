package net

import (
	"encoding/binary"
	"errors"
	"fmt"
)

type QueryRequest struct{ Elements []Point }

const pointLen = 33

func (q *QueryRequest) Encode() []byte {
	buf := appendU32LE(nil, uint32(len(q.Elements)))
	for _, p := range q.Elements {
		buf = append(buf, p...)
	}
	return buf
}

func DecodeQueryRequest(src []byte) (*QueryRequest, error) {
	n, off, err := readU32(src, 0)
	if err != nil {
		return nil, err
	}
	if n > maxElements {
		return nil, fmt.Errorf("too many elements: %d", n)
	}
	req := &QueryRequest{Elements: make([]Point, 0, n)}
	for i := uint32(0); i < n; i++ {
		if off+pointLen > len(src) {
			return nil, errors.New("truncated request element")
		}
		p := make(Point, pointLen)
		copy(p, src[off:off+pointLen])
		req.Elements = append(req.Elements, p)
		off += pointLen
	}
	return req, nil
}

const maxElements = 100000

type MatchedGroup struct {
	Echo    Point
	Payload [][]byte
}

type QueryResponse struct{ Groups []MatchedGroup }

func (q *QueryResponse) Encode() []byte {
	buf := appendU32LE(nil, uint32(len(q.Groups)))
	for _, g := range q.Groups {
		buf = append(buf, g.Echo...)
		buf = appendU32LE(buf, uint32(len(g.Payload)))
		for _, blob := range g.Payload {
			buf = appendU32LE(buf, uint32(len(blob)))
			buf = append(buf, blob...)
		}
	}
	return buf
}

func DecodeQueryResponse(src []byte) (*QueryResponse, error) {
	gn, off, err := readU32(src, 0)
	if err != nil {
		return nil, err
	}
	if gn > maxElements {
		return nil, fmt.Errorf("too many groups: %d", gn)
	}
	resp := &QueryResponse{}
	for i := uint32(0); i < gn; i++ {
		if off+pointLen > len(src) {
			return nil, errors.New("truncated group echo")
		}
		echo := make(Point, pointLen)
		copy(echo, src[off:off+pointLen])
		off += pointLen
		bn, noff, err := readU32(src, off)
		if err != nil {
			return nil, err
		}
		off = noff
		if bn > maxElements {
			return nil, fmt.Errorf("too many blobs in group: %d", bn)
		}
		group := MatchedGroup{Echo: echo, Payload: make([][]byte, 0, bn)}
		for j := uint32(0); j < bn; j++ {
			var blob []byte
			blob, off, err = readBlob(src, off)
			if err != nil {
				return nil, err
			}
			group.Payload = append(group.Payload, blob)
		}
		resp.Groups = append(resp.Groups, group)
	}
	return resp, nil
}

type PointList struct{ Points []Point }

func (p *PointList) Encode() []byte {
	buf := appendU32LE(nil, uint32(len(p.Points)))
	for _, pt := range p.Points {
		buf = append(buf, pt...)
	}
	return buf
}

func DecodePointList(src []byte) (*PointList, error) {
	n, off, err := readU32(src, 0)
	if err != nil {
		return nil, err
	}
	if n > maxElements {
		return nil, fmt.Errorf("too many points: %d", n)
	}
	out := &PointList{Points: make([]Point, 0, n)}
	for i := uint32(0); i < n; i++ {
		if off+pointLen > len(src) {
			return nil, errors.New("truncated point")
		}
		p := make(Point, pointLen)
		copy(p, src[off:off+pointLen])
		out.Points = append(out.Points, p)
		off += pointLen
	}
	return out, nil
}

func readU32(src []byte, off int) (uint32, int, error) {
	if off+4 > len(src) {
		return 0, off, errors.New("truncated u32")
	}
	return binary.LittleEndian.Uint32(src[off : off+4]), off + 4, nil
}

func readBlob(src []byte, off int) ([]byte, int, error) {
	n, off, err := readU32(src, off)
	if err != nil {
		return nil, off, err
	}
	if off+int(n) > len(src) {
		return nil, off, errors.New("truncated blob")
	}
	blob := make([]byte, n)
	copy(blob, src[off:off+int(n)])
	return blob, off + int(n), nil
}

func appendU32LE(dst []byte, v uint32) []byte {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], v)
	return append(dst, b[:]...)
}
