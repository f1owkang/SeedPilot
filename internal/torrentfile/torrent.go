package torrentfile

import (
	"crypto/sha1"
	"fmt"
	"os"

	"github.com/seedpilot/seedpilot/internal/bencode"
)

type Torrent struct {
	InfoHash  [20]byte
	Name      string
	TotalSize int64
}

func Read(path string) (*Torrent, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read torrent %s: %w", path, err)
	}
	tor, err := Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("parse torrent %s: %w", path, err)
	}
	return tor, nil
}

func Parse(raw []byte) (*Torrent, error) {
	root, err := bencode.Decode(raw)
	if err != nil {
		return nil, fmt.Errorf("bencode: %w", err)
	}
	info, ok := root.Get("info")
	if !ok || info.Kind != bencode.KindDict {
		return nil, fmt.Errorf("missing info dict")
	}
	rawInfo := root.Raw("info", raw)
	if rawInfo == nil {
		return nil, fmt.Errorf("missing raw info span")
	}
	tor := &Torrent{}
	tor.InfoHash = sha1.Sum(rawInfo)
	nameV, ok := info.Get("name")
	if !ok || nameV.Kind != bencode.KindString {
		return nil, fmt.Errorf("info dict missing name")
	}
	tor.Name = string(nameV.Bytes)
	size, err := totalSize(info)
	if err != nil {
		return nil, err
	}
	tor.TotalSize = size
	return tor, nil
}

func totalSize(info bencode.Value) (int64, error) {
	if length, ok := info.Get("length"); ok {
		if length.Kind != bencode.KindInt {
			return 0, fmt.Errorf("info.length not an integer")
		}
		return length.Int, nil
	}
	files, ok := info.Get("files")
	if !ok || files.Kind != bencode.KindList {
		return 0, fmt.Errorf("info has neither length nor files")
	}
	var sum int64
	for _, f := range files.List {
		l, ok := f.Get("length")
		if !ok || l.Kind != bencode.KindInt {
			return 0, fmt.Errorf("files entry missing length")
		}
		sum += l.Int
	}
	return sum, nil
}
