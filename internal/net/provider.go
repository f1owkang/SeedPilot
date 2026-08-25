package net

import (
	"context"
	"crypto/ed25519"
	"log/slog"
	"sort"

	"github.com/libp2p/go-libp2p/core/peer"
)

type Provider struct {
	node        *Node
	sk          *ServerKey
	resolver    RecordResolver
	trustedKeys []ed25519.PublicKey
	maxPeers    int
	logger      *slog.Logger
}

func NewProvider(node *Node, sk *ServerKey, resolver RecordResolver, trustedKeys []ed25519.PublicKey, maxPeers int, logger *slog.Logger) *Provider {
	if maxPeers <= 0 {
		maxPeers = 3
	}
	return &Provider{node: node, sk: sk, resolver: resolver, trustedKeys: trustedKeys, maxPeers: maxPeers, logger: logger}
}

func (p *Provider) Name() string { return "psi" }

func (p *Provider) Match(ctx context.Context, infoHashes [][32]byte) ([]Record, error) {
	peers := p.connectedPeers()
	if len(peers) == 0 {
		return nil, nil
	}
	if len(peers) > p.maxPeers {
		sort.SliceStable(peers, func(i, j int) bool { return peers[i] < peers[j] })
		peers = peers[:p.maxPeers]
	}
	raw := make([][]byte, 0, len(infoHashes))
	for _, h := range infoHashes {
		hb := h
		raw = append(raw, hb[:])
	}
	seen := map[[64]byte]bool{}
	var out []Record
	for _, pid := range peers {
		resp, tokens, err := p.node.QueryPeer(ctx, pid, raw)
		if err != nil {
			p.logger.Warn("psi query failed", "peer", shortID(pid), "err", err)
			continue
		}
		recs, err := ExecuteQueryDecoded(ctx, tokens, resp)
		if err != nil {
			p.logger.Warn("psi decode failed", "peer", shortID(pid), "err", err)
			continue
		}
		for _, r := range recs {
			if !p.verifyAny(r) || r.Validate() != nil {
				continue
			}
			key := pairKey(r.HashA, r.HashB)
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, r)
		}
	}
	return out, nil
}

func (p *Provider) connectedPeers() []peer.ID {
	var out []peer.ID
	self := p.node.ID()
	for _, pid := range p.node.host.Network().Peers() {
		if pid != self {
			out = append(out, pid)
		}
	}
	return out
}

func (p *Provider) verifyAny(r Record) bool {
	if len(p.trustedKeys) == 0 {
		return true
	}
	for _, k := range p.trustedKeys {
		if r.Verify(k) {
			return true
		}
	}
	return false
}

func shortID(pid peer.ID) string {
	s := pid.String()
	if len(s) > 12 {
		s = s[:12]
	}
	return s
}

func pairKey(a, b [32]byte) [64]byte {
	var k [64]byte
	copy(k[:32], a[:])
	copy(k[32:], b[:])
	return k
}
