package downloader

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type transmission struct {
	client    *http.Client
	base      string
	username  string
	password  string
	sessionID string
}

func newTransmission(client *http.Client, base, username, password string) *transmission {
	return &transmission{client: client, base: base, username: username, password: password}
}

type trResponse struct {
	Result    string          `json:"result"`
	Arguments json.RawMessage `json:"arguments"`
}

type trTorrent struct {
	HashString string `json:"hashString"`
	Name       string `json:"name"`
	TotalSize  int64  `json:"totalSize"`
	Status     int    `json:"status"`
}

func (t *transmission) call(ctx context.Context, method string, args any, out *json.RawMessage) error {
	payload, err := json.Marshal(map[string]any{"method": method, "arguments": args})
	if err != nil {
		return err
	}
	replayed := false
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.base+"/transmission/rpc", bytes.NewReader(payload))
		if err != nil {
			return err
		}
		req.SetBasicAuth(t.username, t.password)
		req.Header.Set("Content-Type", "application/json")
		if t.sessionID != "" {
			req.Header.Set("X-Transmission-Session-Id", t.sessionID)
		}
		resp, err := t.client.Do(req)
		if err != nil {
			return fmt.Errorf("transmission rpc: %w", err)
		}
		if resp.StatusCode == http.StatusConflict && !replayed {
			t.sessionID = resp.Header.Get("X-Transmission-Session-Id")
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			replayed = true
			continue
		}
		defer resp.Body.Close()
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		if readErr != nil {
			return readErr
		}
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("transmission rpc: status %d", resp.StatusCode)
		}
		var tr trResponse
		if err := json.Unmarshal(body, &tr); err != nil {
			return err
		}
		*out = tr.Arguments
		if tr.Result != "success" && !strings.Contains(tr.Result, "duplicate") {
			return fmt.Errorf("transmission rpc: %s", tr.Result)
		}
		return nil
	}
}

func (t *transmission) ListTorrents(ctx context.Context) ([]Torrent, error) {
	args := map[string]any{"fields": []string{"hashString", "name", "totalSize", "status"}}
	var raw json.RawMessage
	if err := t.call(ctx, "torrent-get", args, &raw); err != nil {
		return nil, err
	}
	var wrapper struct {
		Torrents []trTorrent `json:"torrents"`
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &wrapper); err != nil {
			return nil, err
		}
	}
	out := make([]Torrent, 0, len(wrapper.Torrents))
	for _, tt := range wrapper.Torrents {
		out = append(out, Torrent{InfoHash: tt.HashString, Name: tt.Name, Size: tt.TotalSize, State: trMapStatus(tt.Status)})
	}
	return out, nil
}

func (t *transmission) AddTorrent(ctx context.Context, data []byte, savePath string) error {
	args := map[string]any{"metainfo": base64.StdEncoding.EncodeToString(data)}
	if savePath != "" {
		args["download-dir"] = savePath
	}
	var raw json.RawMessage
	return t.call(ctx, "torrent-add", args, &raw)
}

func (t *transmission) TorrentState(ctx context.Context, infoHash string) (State, error) {
	args := map[string]any{"ids": []string{infoHash}, "fields": []string{"status"}}
	var raw json.RawMessage
	if err := t.call(ctx, "torrent-get", args, &raw); err != nil {
		return StateUnknown, err
	}
	var wrapper struct {
		Torrents []trTorrent `json:"torrents"`
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &wrapper); err != nil {
			return StateUnknown, err
		}
	}
	if len(wrapper.Torrents) == 0 {
		return StateUnknown, nil
	}
	return trMapStatus(wrapper.Torrents[0].Status), nil
}

func trMapStatus(status int) State {
	switch status {
	case 5, 6:
		return StateSeeding
	case 1, 2, 3, 4:
		return StateDownloading
	case 0:
		return StatePaused
	default:
		return StateUnknown
	}
}
