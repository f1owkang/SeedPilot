package reseed

import (
	"context"
	"encoding/hex"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/seedpilot/seedpilot/internal/downloader"
	"github.com/seedpilot/seedpilot/internal/torrentfile"
)

type Result struct {
	Path     string
	InfoHash string
	Name     string
	Size     int64
	SavePath string
	Status   string
	Message  string
}

type Engine struct {
	dl        downloader.Client
	watchDirs []string
	dataRoot  string
	logger    *slog.Logger
}

func New(dl downloader.Client, watchDirs []string, dataRoot string, logger *slog.Logger) *Engine {
	return &Engine{dl: dl, watchDirs: watchDirs, dataRoot: dataRoot, logger: logger}
}

func (e *Engine) Run(ctx context.Context) ([]Result, error) {
	existing, err := e.dl.ListTorrents(ctx)
	if err != nil {
		return nil, fmt.Errorf("list torrents: %w", err)
	}
	have := make(map[string]bool, len(existing))
	for _, t := range existing {
		have[strings.ToLower(t.InfoHash)] = true
	}
	var results []Result
	for _, dir := range e.watchDirs {
		if ctx.Err() != nil {
			return results, ctx.Err()
		}
		entries, err := scanTorrents(dir, e.logger)
		if err != nil {
			e.logger.Warn("scan failed", "dir", dir, "err", err)
			continue
		}
		for _, path := range entries {
			if ctx.Err() != nil {
				return results, ctx.Err()
			}
			result := e.processOne(ctx, path, have)
			if result != nil {
				results = append(results, *result)
			}
		}
	}
	return results, nil
}

func scanTorrents(root string, logger *slog.Logger) ([]string, error) {
	var paths []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			logger.Warn("walk entry skipped", "path", path, "err", err)
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".torrent") {
			return nil
		}
		paths = append(paths, path)
		return nil
	})
	return paths, err
}

func (e *Engine) processOne(ctx context.Context, path string, have map[string]bool) *Result {
	raw, err := os.ReadFile(path)
	if err != nil {
		return failResult(path, fmt.Sprintf("read: %v", err))
	}
	tor, err := torrentfile.Parse(raw)
	if err != nil {
		return failResult(path, fmt.Sprintf("parse %s: %v", path, err))
	}
	hashHex := hex.EncodeToString(tor.InfoHash[:])
	if have[strings.ToLower(hashHex)] {
		e.logger.Debug("already seeding", "path", path, "hash", hashHex)
		return nil
	}
	have[strings.ToLower(hashHex)] = true
	if unsafeName(tor.Name) {
		return &Result{Path: path, InfoHash: hashHex, Name: tor.Name, Size: tor.TotalSize,
			Status: "failed", Message: "unsafe torrent name"}
	}
	savePath := ""
	if e.dataRoot != "" {
		savePath = filepath.Join(e.dataRoot, tor.Name)
		if info, statErr := os.Stat(savePath); statErr != nil || !info.IsDir() {
			return &Result{Path: path, InfoHash: hashHex, Name: tor.Name, Size: tor.TotalSize, SavePath: savePath,
				Status: "skipped", Message: "data directory missing"}
		}
	}
	if err := e.dl.AddTorrent(ctx, raw, savePath); err != nil {
		return &Result{Path: path, InfoHash: hashHex, Name: tor.Name, Size: tor.TotalSize, SavePath: savePath,
			Status: "failed", Message: fmt.Sprintf("add: %v", err)}
	}
	e.logger.Info("backfilled", "path", path, "hash", hashHex, "save_path", savePath)
	return &Result{Path: path, InfoHash: hashHex, Name: tor.Name, Size: tor.TotalSize, SavePath: savePath,
		Status: "pushed"}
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

func failResult(path, msg string) *Result {
	return &Result{Path: path, Status: "failed", Message: msg}
}
