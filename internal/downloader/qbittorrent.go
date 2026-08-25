package downloader

import (
	"context"
	"errors"
	"net/http"
)

type qbittorrent struct {
	client   *http.Client
	base     string
	username string
	password string
}

func newQBittorrent(client *http.Client, base, username, password string) *qbittorrent {
	return &qbittorrent{client: client, base: base, username: username, password: password}
}

var errNotImplemented = errors.New("not implemented")

func (q *qbittorrent) ListTorrents(ctx context.Context) ([]Torrent, error) {
	return nil, errNotImplemented
}

func (q *qbittorrent) AddTorrent(ctx context.Context, data []byte, savePath string) error {
	return errNotImplemented
}

func (q *qbittorrent) TorrentState(ctx context.Context, infoHash string) (State, error) {
	return StateUnknown, errNotImplemented
}
