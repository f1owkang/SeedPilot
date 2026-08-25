package net

import (
	"bytes"
	"crypto/ed25519"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

type Record struct {
	HashA []byte
	HashB []byte
	Size  uint64
	Title string
	Sig   [64]byte
}

func (r Record) Canonical() []byte {
	buf := make([]byte, 0, 24+len(r.Title)+len(r.HashA)+len(r.HashB))
	buf = appendU32(buf, uint32(len(r.HashA)))
	buf = append(buf, r.HashA[:]...)
	buf = appendU32(buf, uint32(len(r.HashB)))
	buf = append(buf, r.HashB[:]...)
	size := make([]byte, 8)
	binary.LittleEndian.PutUint64(size, r.Size)
	buf = appendU32(buf, 8)
	buf = append(buf, size...)
	tb := []byte(r.Title)
	buf = appendU32(buf, uint32(len(tb)))
	buf = append(buf, tb...)
	return buf
}

func appendU32(dst []byte, v uint32) []byte {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], v)
	return append(dst, b[:]...)
}

func (r *Record) Sign(priv ed25519.PrivateKey) {
	r.Sig = [64]byte(ed25519.Sign(priv, r.Canonical()))
}

func (r Record) Verify(pub ed25519.PublicKey) bool {
	return ed25519.Verify(pub, r.Canonical(), r.Sig[:])
}

func (r Record) Validate() error {
	if len(r.HashA) == 0 || len(r.HashB) == 0 {
		return errors.New("record hashes must be non-empty")
	}
	if bytes.Equal(r.HashA, r.HashB) {
		return errors.New("record hashes are equal")
	}
	return nil
}

type KeyPair struct {
	Public  ed25519.PublicKey
	Private ed25519.PrivateKey
}

func GenerateKeyPair(rng io.Reader) (KeyPair, error) {
	pub, priv, err := ed25519.GenerateKey(rng)
	if err != nil {
		return KeyPair{}, fmt.Errorf("generate ed25519 key: %w", err)
	}
	return KeyPair{Public: pub, Private: priv}, nil
}
