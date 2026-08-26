package downloader

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
)

type qbittorrent struct {
	client   *http.Client
	base     string
	username string
	password string
	sid      string
	sidName  string
}

func newQBittorrent(client *http.Client, base, username, password string) *qbittorrent {
	return &qbittorrent{client: client, base: base, username: username, password: password}
}

var errNotImplemented = errors.New("not implemented")

func (q *qbittorrent) login(ctx context.Context) error {
	form := url.Values{"username": {q.username}, "password": {q.password}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, q.base+"/api/v2/auth/login", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := q.client.Do(req)
	if err != nil {
		return fmt.Errorf("qbittorrent login: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if (resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent) ||
		(resp.StatusCode == http.StatusOK && !strings.HasPrefix(string(body), "Ok.")) {
		return fmt.Errorf("qbittorrent login: status %d body %q", resp.StatusCode, string(body))
	}
	for _, c := range resp.Cookies() {
		if c.Name == "SID" || strings.HasPrefix(c.Name, "QBT_SID_") {
			q.sid = c.Value
			q.sidName = c.Name
			break
		}
	}
	if q.sid == "" {
		return fmt.Errorf("qbittorrent login: no SID cookie")
	}
	return nil
}

func (q *qbittorrent) do(ctx context.Context, build func() (*http.Request, error), handle func(*http.Response) error) error {
	resp, err := q.attempt(ctx, build)
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusForbidden {
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if err := q.login(ctx); err != nil {
			return err
		}
		resp, err = q.attempt(ctx, build)
		if err != nil {
			return err
		}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, resp.Body)
		return fmt.Errorf("qbittorrent api: status %d", resp.StatusCode)
	}
	return handle(resp)
}

func (q *qbittorrent) attempt(ctx context.Context, build func() (*http.Request, error)) (*http.Response, error) {
	req, err := build()
	if err != nil {
		return nil, err
	}
	if q.sid != "" {
		cookieName := q.sidName
		if cookieName == "" {
			cookieName = "SID"
		}
		req.AddCookie(&http.Cookie{Name: cookieName, Value: q.sid})
	}
	return q.client.Do(req)
}

func ensureSession(ctx context.Context, q *qbittorrent) error {
	if q.sid == "" {
		return q.login(ctx)
	}
	return nil
}

func (q *qbittorrent) ListTorrents(ctx context.Context) ([]Torrent, error) {
	if err := ensureSession(ctx, q); err != nil {
		return nil, err
	}
	var list []qbAPITorrent
	err := q.do(ctx, func() (*http.Request, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, q.base+"/api/v2/torrents/info", nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Referer", q.base)
		return req, nil
	}, func(resp *http.Response) error {
		return json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&list)
	})
	if err != nil {
		return nil, err
	}
	return toTorrents(list), nil
}

func (q *qbittorrent) AddTorrent(ctx context.Context, data []byte, savePath string) error {
	if err := ensureSession(ctx, q); err != nil {
		return err
	}
	return q.do(ctx, func() (*http.Request, error) {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, err := writer.CreateFormFile("torrents", "a.torrent")
		if err != nil {
			return nil, err
		}
		if _, err := part.Write(data); err != nil {
			return nil, err
		}
		if savePath != "" {
			if err := writer.WriteField("savepath", savePath); err != nil {
				return nil, err
			}
		}
		if err := writer.Close(); err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, q.base+"/api/v2/torrents/add", body)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", writer.FormDataContentType())
		return req, nil
	}, func(resp *http.Response) error {
		payload, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if strings.HasPrefix(string(payload), "Fails.") {
			return fmt.Errorf("qbittorrent add rejected")
		}
		return nil
	})
}

func (q *qbittorrent) TorrentState(ctx context.Context, infoHash string) (State, error) {
	if err := ensureSession(ctx, q); err != nil {
		return StateUnknown, err
	}
	u := q.base + "/api/v2/torrents/info?hashes=" + url.QueryEscape(infoHash)
	var list []qbAPITorrent
	err := q.do(ctx, func() (*http.Request, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return nil, err
		}
		return req, nil
	}, func(resp *http.Response) error {
		return json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&list)
	})
	if err != nil {
		return StateUnknown, err
	}
	torrents := toTorrents(list)
	if len(torrents) == 0 {
		return StateUnknown, nil
	}
	return torrents[0].State, nil
}

type qbAPITorrent struct {
	Hash  string `json:"hash"`
	Name  string `json:"name"`
	Size  int64  `json:"size"`
	State string `json:"state"`
}

func mapState(s string) State {
	switch s {
	case "uploading", "stalledUP", "stoppedUP", "pausedUP", "forcedUP":
		return StateSeeding
	case "downloading", "stalledDL", "forcedDL", "queuedDL", "metaDL", "checkingDL":
		return StateDownloading
	case "pausedDL", "stoppedDL":
		return StatePaused
	default:
		return StateUnknown
	}
}

func toTorrents(list []qbAPITorrent) []Torrent {
	out := make([]Torrent, 0, len(list))
	for _, t := range list {
		out = append(out, Torrent{InfoHash: t.Hash, Name: t.Name, Size: t.Size, State: mapState(t.State)})
	}
	return out
}
