package torrentfile_test

import (
	"bytes"
	"crypto/sha1"
	"strconv"
	"testing"

	"github.com/seedpilot/seedpilot/internal/torrentfile"
)

func buildSingleFileInfo(name string, length int64) []byte {
	var buf bytes.Buffer
	buf.WriteString("d6:lengthi")
	buf.WriteString(int64String(length))
	buf.WriteString("e4:name")
	buf.WriteString(int64String(int64(len(name))))
	buf.WriteString(":")
	buf.WriteString(name)
	buf.WriteString("e")
	return buf.Bytes()
}

func wrapTorrent(infoRaw []byte) []byte {
	var buf bytes.Buffer
	buf.WriteString("d8:announce3:foo4:info")
	buf.Write(infoRaw)
	buf.WriteString("e")
	return buf.Bytes()
}

func int64String(n int64) string {
	return strconvFormat(n)
}

func strconvFormat(n int64) string {
	return strconv.FormatInt(n, 10)
}

const testInfoName = "ubuntu.iso"

func TestParseSingleFileTorrent(t *testing.T) {
	raw := wrapTorrent(buildSingleFileInfo(testInfoName, 900))
	tor, err := torrentfile.Parse(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	wantHash := sha1.Sum([]byte("d6:lengthi900e4:name" + strconvFormat(int64(len(testInfoName))) + ":" + testInfoName + "e"))
	if tor.InfoHash != wantHash {
		t.Fatalf("infohash = %x, want %x", tor.InfoHash, wantHash)
	}
	if tor.Name != testInfoName || tor.TotalSize != 900 {
		t.Fatalf("tor = %+v", tor)
	}
}

func TestParseMultiFileTorrent(t *testing.T) {
	info := []byte("d5:filesld6:lengthi100eed6:lengthi250eee4:name4:datae")
	raw := wrapTorrent(info)
	tor, err := torrentfile.Parse(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if tor.TotalSize != 350 || tor.Name != "data" {
		t.Fatalf("tor = %+v", tor)
	}
}

func TestParseMissingInfo(t *testing.T) {
	if _, err := torrentfile.Parse([]byte("d8:announce3:fooe")); err == nil {
		t.Fatal("expected error for missing info dict")
	}
}

func TestParseGarbage(t *testing.T) {
	if _, err := torrentfile.Parse([]byte("not-a-torrent")); err == nil {
		t.Fatal("expected error for garbage input")
	}
}

func TestReadFromDisk(t *testing.T) {
	path := t.TempDir() + "/a.torrent"
	raw := wrapTorrent(buildSingleFileInfo("disk-file", 7))
	if err := osWriteFile(path, raw); err != nil {
		t.Fatal(err)
	}
	tor, err := torrentfile.Read(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if tor.Name != "disk-file" || tor.TotalSize != 7 {
		t.Fatalf("tor = %+v", tor)
	}
}

func TestReadMissingFile(t *testing.T) {
	if _, err := torrentfile.Read(t.TempDir() + "/nope.torrent"); err == nil {
		t.Fatal("expected error for missing file")
	}
}
