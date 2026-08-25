package net

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p-kad-dht"
	"github.com/libp2p/go-libp2p-pubsub"
	"github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
)

const ProtocolID = "/seedpilot/psi/1"

func LoadOrCreateIdentity(path string) (crypto.PrivKey, error) {
	if data, err := os.ReadFile(path); err == nil {
		return crypto.UnmarshalPrivateKey(data)
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("read identity: %w", err)
	}
	priv, _, err := crypto.GenerateEd25519Key(rand.Reader)
	if err != nil {
		return nil, err
	}
	marshaled, err := crypto.MarshalPrivateKey(priv)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, marshaled, 0o600); err != nil {
		return nil, fmt.Errorf("write identity: %w", err)
	}
	return priv, nil
}

type NodeConfig struct {
	ListenAddrs   []string
	Bootstrap     []string
	Topic         string
	MaxQueryPeers int
}

type Node struct {
	host        host.Host
	sk          *ServerKey
	resolver    RecordResolver
	logger      *slog.Logger
	topic       string
	topicHandle *pubsub.Topic
	kadDHT      *dht.IpfsDHT
}

func NewNode(ctx context.Context, cfg NodeConfig, priv crypto.PrivKey, sk *ServerKey, resolver RecordResolver, logger *slog.Logger) (*Node, error) {
	listen := cfg.ListenAddrs
	if len(listen) == 0 {
		listen = []string{"/ip4/0.0.0.0/tcp/0"}
	}
	h, err := libp2p.New(
		libp2p.Identity(priv),
		libp2p.ListenAddrStrings(listen...),
		libp2p.NATPortMap(),
	)
	if err != nil {
		return nil, fmt.Errorf("start libp2p host: %w", err)
	}
	n := &Node{host: h, sk: sk, resolver: resolver, logger: logger, topic: cfg.Topic}

	ps, err := pubsub.NewGossipSub(ctx, h)
	if err != nil {
		logger.Warn("gossipsub init failed", "err", err)
	} else if cfg.Topic != "" {
		topic, joinErr := ps.Join(cfg.Topic)
		if joinErr != nil {
			logger.Warn("join topic failed", "err", joinErr)
		} else {
			n.topicHandle = topic
		}
	}

	if len(cfg.Bootstrap) > 0 {
		var infos []peer.AddrInfo
		for _, s := range cfg.Bootstrap {
			ai, perr := peer.AddrInfoFromString(s)
			if perr != nil {
				logger.Warn("bad bootstrap addr", "addr", s, "err", perr)
				continue
			}
			infos = append(infos, *ai)
		}
		if len(infos) > 0 {
			kd, derr := dht.New(h,
				dht.Mode(dht.ModeServer),
				dht.BootstrapPeers(infos...),
				dht.ProtocolPrefix("/seedpilot"))
			if derr != nil {
				logger.Warn("dht init failed", "err", derr)
			} else if berr := kd.Bootstrap(ctx); berr != nil {
				logger.Warn("dht bootstrap failed", "err", berr)
			} else {
				n.kadDHT = kd
			}
		}
		n.Connect(ctx, cfg.Bootstrap)
	}

	h.SetStreamHandler(ProtocolID, func(s network.Stream) {
		defer s.Close()
		reqPayload, err := readFrame(s)
		if err != nil {
			s.Reset()
			return
		}
		req, err := DecodeQueryRequest(reqPayload)
		if err != nil {
			s.Reset()
			return
		}
		echoes, err := HandleQueryPhase1(req, sk)
		if err != nil {
			s.Reset()
			return
		}
		if err := writeFrame(s, echoes.Encode()); err != nil {
			s.Reset()
			return
		}
		tokenPayload, err := readFrame(s)
		if err != nil {
			s.Reset()
			return
		}
		tokens, err := DecodePointList(tokenPayload)
		if err != nil {
			s.Reset()
			return
		}
		resp, err := HandleQueryPhase2(tokens, sk, resolver)
		if err != nil {
			s.Reset()
			return
		}
		if err := writeFrame(s, resp.Encode()); err != nil {
			s.Reset()
		}
	})

	if len(cfg.Bootstrap) > 0 {
		n.Connect(ctx, cfg.Bootstrap)
	}
	return n, nil
}

func (n *Node) ID() peer.ID { return n.host.ID() }

func (n *Node) AddrStrings() []string {
	var out []string
	for _, a := range n.host.Addrs() {
		out = append(out, a.String()+"/p2p/"+n.host.ID().String())
	}
	return out
}

func (n *Node) Connect(ctx context.Context, addrs []string) error {
	for _, s := range addrs {
		ai, err := peer.AddrInfoFromString(s)
		if err != nil {
			n.logger.Warn("bad bootstrap addr", "addr", s, "err", err)
			continue
		}
		if err := n.host.Connect(ctx, *ai); err != nil {
			n.logger.Warn("bootstrap connect failed", "addr", s, "err", err)
			continue
		}
	}
	return nil
}

const maxFrame = 64 << 20

func writeFrame(w io.Writer, payload []byte) error {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], uint32(len(payload)))
	if _, err := w.Write(b[:]); err != nil {
		return err
	}
	_, err := w.Write(payload)
	return err
}

func readFrame(r io.Reader) ([]byte, error) {
	var b [4]byte
	if _, err := io.ReadFull(r, b[:]); err != nil {
		return nil, err
	}
	n := binary.LittleEndian.Uint32(b[:])
	if n > maxFrame {
		return nil, errors.New("frame too large")
	}
	buf := make([]byte, n)
	_, err := io.ReadFull(r, buf)
	return buf, err
}

func (n *Node) QueryPeer(ctx context.Context, p peer.ID, rawElements [][]byte) (*QueryResponse, []Point, error) {
	stream, err := n.host.NewStream(ctx, p, ProtocolID)
	if err != nil {
		return nil, nil, fmt.Errorf("open stream: %w", err)
	}
	defer stream.Close()
	bk, err := NewBlindingKey(rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	blinded := make([]Point, 0, len(rawElements))
	for _, raw := range rawElements {
		blinded = append(blinded, bk.Blind(raw))
	}
	if err := writeFrame(stream, (&QueryRequest{Elements: blinded}).Encode()); err != nil {
		return nil, nil, err
	}
	echoPayload, err := readFrame(stream)
	if err != nil {
		return nil, nil, err
	}
	echoes, err := DecodePointList(echoPayload)
	if err != nil {
		return nil, nil, err
	}
	tokens := &PointList{Points: make([]Point, 0, len(echoes.Points))}
	for _, e := range echoes.Points {
		u, uerr := bk.Unblind(e)
		if uerr != nil {
			return nil, nil, uerr
		}
		tokens.Points = append(tokens.Points, u)
	}
	if err := writeFrame(stream, tokens.Encode()); err != nil {
		return nil, nil, err
	}
	respPayload, err := readFrame(stream)
	if err != nil {
		return nil, nil, err
	}
	resp, err := DecodeQueryResponse(respPayload)
	if err != nil {
		return nil, nil, err
	}
	return resp, tokens.Points, nil
}

func (n *Node) Close() error {
	if n.kadDHT != nil {
		_ = n.kadDHT.Close()
	}
	return n.host.Close()
}
