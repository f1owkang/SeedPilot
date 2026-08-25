package reseed_test

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/seedpilot/seedpilot/internal/net"
	"github.com/seedpilot/seedpilot/internal/reseed"
	"github.com/seedpilot/seedpilot/internal/sitesearch"
	"github.com/seedpilot/seedpilot/internal/torrentfile"
)

type stubSearcher struct {
	name        string
	results     []sitesearch.SearchResult
	err         error
	downloads   map[string][]byte
	dlErr       error
	searchCalls int
}

func (s *stubSearcher) Name() string { return s.name }

func (s *stubSearcher) Search(ctx context.Context, title string) ([]sitesearch.SearchResult, error) {
	s.searchCalls++
	if s.err != nil {
		return nil, s.err
	}
	return s.results, nil
}

func (s *stubSearcher) Download(ctx context.Context, id string) ([]byte, error) {
	if s.dlErr != nil {
		return nil, s.dlErr
	}
	return s.downloads[id], nil
}

func buildRawTorrent(name string, length int64) []byte {
	info := "d6:lengthi" + strconv.FormatInt(length, 10) + "e4:name" + strconv.Itoa(len(name)) + ":" + name + "e"
	return []byte("d8:announce3:foo4:info" + info + "e")
}

func recordFor(raw []byte, size uint64) net.Record {
	tor, err := torrentfile.Parse(raw)
	if err != nil {
		panic(err)
	}
	return net.Record{
		HashA: append([]byte(nil), tor.InfoHash[:]...),
		HashB: []byte("bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"),
		Size:  size,
		Title: tor.Name,
	}
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestFetchMatchesExactSizeAndVerifiesHash(t *testing.T) {
	raw := buildRawTorrent("Wanted.Pack", 4096)
	rec := recordFor(raw, 4096)
	stub := &stubSearcher{
		name: "site-a",
		results: []sitesearch.SearchResult{
			{ID: "55", Title: rec.Title, Size: 2048},
			{ID: "56", Title: rec.Title, Size: 4096},
		},
		downloads: map[string][]byte{"56": raw},
	}
	ac := reseed.NewAcquirer([]sitesearch.Searcher{stub}, discardLogger())
	got, err := ac.Fetch(context.Background(), rec)
	if err != nil {
		t.Fatal(err)
	}
	tor, _ := torrentfile.Parse(raw)
	wantHex := hex.EncodeToString(tor.InfoHash[:])
	if got.SourceSite != "site-a" || got.InfoHashHex != wantHex || !bytes.Equal(got.Raw, raw) {
		t.Fatalf("fetched = %+v", got)
	}
}

func TestFetchRejectsHashMismatch(t *testing.T) {
	raw := buildRawTorrent("Impostor", 100)
	rec := recordFor(buildRawTorrent("Other", 100), 100)
	stub := &stubSearcher{name: "evil", results: []sitesearch.SearchResult{{ID: "1", Title: rec.Title, Size: 100}}, downloads: map[string][]byte{"1": raw}}
	ac := reseed.NewAcquirer([]sitesearch.Searcher{stub}, discardLogger())
	if _, err := ac.Fetch(context.Background(), rec); err == nil {
		t.Fatal("expected hash mismatch error")
	}
}

func TestFetchNoCandidateAnySite(t *testing.T) {
	rec := recordFor(buildRawTorrent("Nothing", 10), 10)
	s1 := &stubSearcher{name: "s1", results: []sitesearch.SearchResult{{ID: "1", Title: rec.Title, Size: 999}}}
	s2 := &stubSearcher{name: "s2", err: errors.New("down")}
	ac := reseed.NewAcquirer([]sitesearch.Searcher{s1, s2}, discardLogger())
	_, err := ac.Fetch(context.Background(), rec)
	if err == nil || !bytes.Contains([]byte(err.Error()), []byte("2")) {
		t.Fatalf("err = %v, want tried-site count 2", err)
	}
}

func TestPrepareAndPushRejectsUnsafeNames(t *testing.T) {
	raw := buildRawTorrent("benign", 64)
	stub := &stubClient{}
	status, note, err := reseed.PrepareAndPush(context.Background(), stub, raw, "../evil", "", discardLogger())
	if err == nil || status != "skipped" || !bytes.Contains([]byte(err.Error()), []byte("unsafe torrent name")) {
		t.Fatalf("status=%s note=%q err=%v", status, note, err)
	}
	if len(stub.added) != 0 {
		t.Fatal("must not push")
	}
}

func TestPrepareAndPushPaths(t *testing.T) {
	raw := buildRawTorrent("Push.Me", 64)
	dataRoot := t.TempDir()
	if err := os.Mkdir(filepath.Join(dataRoot, "Push.Me"), 0o755); err != nil {
		t.Fatal(err)
	}
	stub := &stubClient{}
	status, note, err := reseed.PrepareAndPush(context.Background(), stub, raw, "Push.Me", dataRoot, discardLogger())
	if err != nil || status != "pushed-unverified" || note != "state probe: unknown" {
		t.Fatalf("status=%s note=%q err=%v", status, note, err)
	}
	if len(stub.added) != 1 {
		t.Fatalf("added=%d", len(stub.added))
	}

	missingRoot := t.TempDir()
	status, note, err = reseed.PrepareAndPush(context.Background(), stub, raw, "Push.Me", missingRoot, discardLogger())
	if err == nil || status != "skipped" || note != "" || !bytes.Contains([]byte(err.Error()), []byte("data directory missing")) {
		t.Fatalf("missing-data path: status=%s note=%q err=%v", status, note, err)
	}

	failStub := &stubClient{addErr: errors.New("refused")}
	status, note, err = reseed.PrepareAndPush(context.Background(), failStub, raw, "Push.Me", "", discardLogger())
	if err == nil || status != "failed" || note != "" {
		t.Fatalf("fail path: status=%s note=%q err=%v", status, note, err)
	}
}
