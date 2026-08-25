package downloader

import (
	"context"
	"net/http"
)

type transmission struct {
	client   *http.Client
	base     string
	username string
	password string
}

func newTransmission(client *http.Client, base, username, password string) *transmission {
	return &transmission{client: client, base: base, username: username, password: password}
}

func (t *transmission) ListTorrents(ctx context.Context) ([]Torrent, error) {
	return nil, errNotImplemented
}

func (t *transmission) AddTorrent(ctx context.Context, data []byte, savePath string) error {
	return errNotImplemented
}

func (t *transmission) TorrentState(ctx context.Context, infoHash string) (State, error) {
	return StateUnknown, errNotImplemented
}
