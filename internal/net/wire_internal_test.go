package net

import (
	"encoding/binary"
	"testing"
)

func TestDecodeRequestRejectsOversizedCount(t *testing.T) {
	src := make([]byte, 4+pointLen*(maxElements+1))
	binary.LittleEndian.PutUint32(src, maxElements+1)
	if _, err := DecodeQueryRequest(src); err == nil {
		t.Fatal("expected error for element count over limit")
	}
}

func TestDecodeQueryResponseRejectsAbsurdCounts(t *testing.T) {
	huge := appendU32LE(nil, 0xFFFFFFFF)
	if _, err := DecodeQueryResponse(huge); err == nil {
		t.Fatal("expected error for absurd group count")
	}
	oneGroup := append(appendU32LE(nil, 1), make([]byte, pointLen)...)
	oneGroup = append(oneGroup, appendU32LE(nil, 0xFFFFFFFF)...)
	if _, err := DecodeQueryResponse(oneGroup); err == nil {
		t.Fatal("expected error for absurd blob count")
	}
}
