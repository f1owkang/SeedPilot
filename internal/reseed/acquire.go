package reseed

import (
	"context"
	"encoding/hex"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/seedpilot/seedpilot/internal/downloader"
	net "github.com/seedpilot/seedpilot/internal/net"
	"github.com/seedpilot/seedpilot/internal/sitesearch"
	"github.com/seedpilot/seedpilot/internal/torrentfile"
)

type Fetched struct {
	Raw         []byte
	InfoHashHex string
	Name        string
	Size        int64
	SourceSite  string
}

type Acquirer struct {
	sites  []sitesearch.Searcher
	logger *slog.Logger
}

func NewAcquirer(sites []sitesearch.Searcher, logger *slog.Logger) *Acquirer {
	return &Acquirer{sites: sites, logger: logger}
}

func (a *Acquirer) Fetch(ctx context.Context, rec net.Record) (Fetched, error) {
	tried := 0
	for _, site := range a.sites {
		if ctx.Err() != nil {
			return Fetched{}, ctx.Err()
		}
		tried++
		results, err := site.Search(ctx, rec.Title)
		if err != nil {
			a.logger.Warn("site search failed", "site", site.Name(), "err", err)
			continue
		}
		for _, cand := range results {
			if cand.Size != int64(rec.Size) || cand.ID == "" {
				continue
			}
			raw, err := site.Download(ctx, cand.ID)
			if err != nil {
				a.logger.Warn("site download failed", "site", site.Name(), "id", cand.ID, "err", err)
				continue
			}
			tor, err := torrentfile.Parse(raw)
			if err != nil {
				continue
			}
			ih := tor.InfoHash[:]
			if !bytesEqual(ih, rec.HashA) && !bytesEqual(ih, rec.HashB) {
				continue
			}
			return Fetched{Raw: raw, InfoHashHex: hex.EncodeToString(ih), Name: tor.Name, Size: tor.TotalSize, SourceSite: site.Name()}, nil
		}
	}
	return Fetched{}, fmt.Errorf("no site yielded matching torrent after trying %d", tried)
}

func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func unsafeName(name string) bool {
	if name == "" || strings.ContainsAny(name, `/\`) {
		return true
	}
	if filepath.IsAbs(name) || strings.Contains(name, "..") {
		return true
	}
	return false
}

func PrepareAndPush(ctx context.Context, dl downloader.Client, raw []byte, name, dataRoot string, logger *slog.Logger) (string, string, error) {
	if unsafeName(name) {
		return "skipped", "", fmt.Errorf("unsafe torrent name: %q", name)
	}
	savePath := ""
	if dataRoot != "" {
		savePath = filepath.Join(dataRoot, name)
		if info, err := os.Stat(savePath); err != nil || !info.IsDir() {
			return "skipped", "", fmt.Errorf("data directory missing: %s", savePath)
		}
	}
	if err := dl.AddTorrent(ctx, raw, savePath); err != nil {
		return "failed", "", err
	}
	tor, perr := torrentfile.Parse(raw)
	if perr != nil {
		return "pushed-unverified", "state probe skipped: torrent unparsable", nil
	}
	state, serr := dl.TorrentState(ctx, hex.EncodeToString(tor.InfoHash[:]))
	if serr != nil {
		logger.Warn("post-push state probe inconclusive", "err", serr)
		return "pushed-unverified", fmt.Sprintf("state probe failed: %v", serr), nil
	}
	if state == downloader.StateUnknown {
		note := "state probe: unknown"
		logger.Warn("post-push state probe inconclusive", "err", note)
		return "pushed-unverified", note, nil
	}
	return "pushed", "", nil
}

func normalizePushStatus(status string, err error) string {
	switch {
	case err != nil && status == "skipped":
		return "skipped"
	case err != nil:
		return "failed"
	case status == "pushed-unverified":
		return "pushed"
	default:
		return status
	}
}

func messageFrom(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func joinNonEmpty(a, b string) string {
	switch {
	case a == "":
		return b
	case b == "":
		return a
	default:
		return a + "; " + b
	}
}
