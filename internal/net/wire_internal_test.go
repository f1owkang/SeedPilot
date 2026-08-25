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
