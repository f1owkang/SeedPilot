package bencode

import (
	"errors"
	"fmt"
	"strconv"
)

var ErrTruncated = errors.New("bencode: unexpected end of input")

const maxDepth = 64

type Kind int

const (
	KindInt Kind = iota
	KindString
	KindList
	KindDict
)

type Span struct {
	Start int
	End   int
}

type Value struct {
	Kind  Kind
	Int   int64
	Bytes []byte
	List  []Value
	Keys  []string
	Dict  map[string]Value
	Raws  map[string]Span
}

func (v Value) Get(key string) (Value, bool) {
	got, ok := v.Dict[key]
	return got, ok
}

func (v Value) Raw(key string, src []byte) []byte {
	span, ok := v.Raws[key]
	if !ok {
		return nil
	}
	return src[span.Start:span.End]
}

func Decode(src []byte) (Value, error) {
	v, next, err := decodeValue(src, 0, 0)
	if err != nil {
		return Value{}, err
	}
	if next != len(src) {
		return Value{}, fmt.Errorf("bencode: %d trailing bytes after top-level value", len(src)-next)
	}
	return v, nil
}

func decodeValue(src []byte, pos int, depth int) (Value, int, error) {
	if depth > maxDepth {
		return Value{}, pos, fmt.Errorf("bencode: nesting deeper than %d", maxDepth)
	}
	if pos >= len(src) {
		return Value{}, pos, ErrTruncated
	}
	switch c := src[pos]; c {
	case 'i':
		return decodeInt(src, pos)
	case 'l':
		return decodeList(src, pos, depth+1)
	case 'd':
		return decodeDict(src, pos, depth+1)
	default:
		if c >= '0' && c <= '9' {
			return decodeString(src, pos)
		}
		return Value{}, pos, fmt.Errorf("bencode: invalid type byte %q at offset %d", c, pos)
	}
}

func decodeInt(src []byte, pos int) (Value, int, error) {
	end := bytesIndex(src, pos+1, 'e')
	if end < 0 {
		return Value{}, pos, ErrTruncated
	}
	digits := string(src[pos+1 : end])
	if err := validateIntDigits(digits); err != nil {
		return Value{}, pos, err
	}
	n, err := strconv.ParseInt(digits, 10, 64)
	if err != nil {
		return Value{}, pos, fmt.Errorf("bencode: integer overflow %q", digits)
	}
	return Value{Kind: KindInt, Int: n}, end + 1, nil
}

func validateIntDigits(digits string) error {
	if digits == "" {
		return errors.New("bencode: empty integer")
	}
	if digits == "-0" {
		return errors.New("bencode: negative zero integer")
	}
	if len(digits) > 1 && digits[0] == '0' {
		return errors.New("bencode: leading zero integer")
	}
	if len(digits) > 2 && digits[0] == '-' && digits[1] == '0' {
		return errors.New("bencode: leading zero in negative integer")
	}
	for i := 0; i < len(digits); i++ {
		c := digits[i]
		if c == '-' && i == 0 {
			continue
		}
		if c < '0' || c > '9' {
			return fmt.Errorf("bencode: invalid digit %q in integer", c)
		}
	}
	return nil
}

func decodeString(src []byte, pos int) (Value, int, error) {
	colon := bytesIndex(src, pos, ':')
	if colon < 0 {
		return Value{}, pos, ErrTruncated
	}
	n, err := strconv.ParseInt(string(src[pos:colon]), 10, 64)
	if err != nil || n < 0 {
		return Value{}, pos, fmt.Errorf("bencode: bad string length %q", string(src[pos:colon]))
	}
	if n > int64(len(src)) {
		return Value{}, pos, ErrTruncated
	}
	start := colon + 1
	end := start + int(n)
	if end > len(src) || start > end {
		return Value{}, pos, ErrTruncated
	}
	return Value{Kind: KindString, Bytes: src[start:end]}, end, nil
}

func decodeList(src []byte, pos int, depth int) (Value, int, error) {
	list := []Value{}
	pos++
	for {
		if pos >= len(src) {
			return Value{}, pos, ErrTruncated
		}
		if src[pos] == 'e' {
			return Value{Kind: KindList, List: list}, pos + 1, nil
		}
		elem, next, err := decodeValue(src, pos, depth)
		if err != nil {
			return Value{}, next, err
		}
		list = append(list, elem)
		pos = next
	}
}

func decodeDict(src []byte, pos int, depth int) (Value, int, error) {
	dict := map[string]Value{}
	keys := []string{}
	raws := map[string]Span{}
	pos++
	for {
		if pos >= len(src) {
			return Value{}, pos, ErrTruncated
		}
		if src[pos] == 'e' {
			return Value{Kind: KindDict, Keys: keys, Dict: dict, Raws: raws}, pos + 1, nil
		}
		keyV, next, err := decodeString(src, pos)
		if err != nil {
			return Value{}, next, fmt.Errorf("bencode: dict key must be string: %w", err)
		}
		key := string(keyV.Bytes)
		valStart := next
		val, valEnd, err := decodeValue(src, valStart, depth)
		if err != nil {
			return Value{}, valEnd, err
		}
		if _, dup := dict[key]; !dup {
			keys = append(keys, key)
		}
		dict[key] = val
		raws[key] = Span{Start: valStart, End: valEnd}
		pos = valEnd
	}
}

func bytesIndex(src []byte, from int, c byte) int {
	for i := from; i < len(src); i++ {
		if src[i] == c {
			return i
		}
	}
	return -1
}
