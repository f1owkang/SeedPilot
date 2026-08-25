package bencode_test

import (
	"bytes"
	"testing"

	"github.com/seedpilot/seedpilot/internal/bencode"
)

func TestDecodeInt(t *testing.T) {
	v, err := bencode.Decode([]byte("i42e"))
	if err != nil || v.Kind != bencode.KindInt || v.Int != 42 {
		t.Fatalf("v=%+v err=%v", v, err)
	}
}

func TestDecodeNegativeInt(t *testing.T) {
	v, err := bencode.Decode([]byte("i-7e"))
	if err != nil || v.Int != -7 {
		t.Fatalf("v=%+v err=%v", v, err)
	}
}

func TestDecodeString(t *testing.T) {
	v, err := bencode.Decode([]byte("5:hello"))
	if err != nil || v.Kind != bencode.KindString || !bytes.Equal(v.Bytes, []byte("hello")) {
		t.Fatalf("v=%+v err=%v", v, err)
	}
}

func TestDecodeBinaryString(t *testing.T) {
	payload := []byte{0x00, 0xff, 0x10}
	src := append([]byte("3:"), payload...)
	v, err := bencode.Decode(src)
	if err != nil || !bytes.Equal(v.Bytes, payload) {
		t.Fatalf("v=%+v err=%v", v, err)
	}
}

func TestDecodeList(t *testing.T) {
	v, err := bencode.Decode([]byte("li1ei2e4:teste"))
	if err != nil || v.Kind != bencode.KindList || len(v.List) != 3 {
		t.Fatalf("v=%+v err=%v", v, err)
	}
	if v.List[0].Int != 1 || v.List[1].Int != 2 || string(v.List[2].Bytes) != "test" {
		t.Fatalf("elements wrong: %+v", v.List)
	}
}

func TestDecodeDictAndRawSpan(t *testing.T) {
	src := []byte("d4:name3:abc4:infod6:lengthi9eee")
	v, err := bencode.Decode(src)
	if err != nil {
		t.Fatal(err)
	}
	name, ok := v.Get("name")
	if !ok || name.Kind != bencode.KindString || string(name.Bytes) != "abc" {
		t.Fatalf("name=%+v ok=%v", name, ok)
	}
	info, ok := v.Get("info")
	if !ok || info.Kind != bencode.KindDict {
		t.Fatalf("info missing: %+v", info)
	}
	rawInfo := v.Raw("info", src)
	want := []byte("d6:lengthi9ee")
	if !bytes.Equal(rawInfo, want) {
		t.Fatalf("raw info = %q, want %q", rawInfo, want)
	}
	length, ok := info.Get("length")
	if !ok || length.Int != 9 {
		t.Fatalf("length=%+v ok=%v", length, ok)
	}
}

func TestDecodeDictKeysOrder(t *testing.T) {
	v, _ := bencode.Decode([]byte("d1:ai1e1:zi2e1:ai3ee"))
	if len(v.Keys) != 2 || v.Keys[0] != "a" || v.Keys[1] != "z" {
		t.Fatalf("keys=%v", v.Keys)
	}
}

func TestDecodeErrors(t *testing.T) {
	cases := map[string]string{
		"empty":         "",
		"truncated":     "i4",
		"badInt":        "ixle",
		"leadingZero":   "i04e",
		"strNoColon":    "5hello",
		"strShort":      "9:ab",
		"dictKeyNotStr": "di1ei2ee",
		"trailing":      "i1ei2e",
		"listUnclosed":  "li1e",
	}
	for name, src := range cases {
		if _, err := bencode.Decode([]byte(src)); err == nil {
			t.Errorf("%s: expected error for %q", name, src)
		}
	}
}

func TestDecodeRejectsDeepNesting(t *testing.T) {
	src := bytes.Repeat([]byte("l"), 100)
	src = append(src, bytes.Repeat([]byte("e"), 100)...)
	if _, err := bencode.Decode(src); err == nil {
		t.Fatal("expected depth limit error")
	}
}

func TestRawMissingKey(t *testing.T) {
	src := []byte("d1:a1:be")
	v, _ := bencode.Decode(src)
	if got := v.Raw("nope", src); got != nil {
		t.Fatalf("raw = %q, want nil", got)
	}
}
