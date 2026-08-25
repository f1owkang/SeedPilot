package net

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/big"
)

var curve = elliptic.P256()

type Point []byte

func Compress(x, y *big.Int) Point {
	return elliptic.MarshalCompressed(curve, x, y)
}

func Decompress(p Point) (*big.Int, *big.Int, error) {
	if len(p) != 33 {
		return nil, nil, fmt.Errorf("point length %d, want 33", len(p))
	}
	x, y := elliptic.UnmarshalCompressed(curve, p)
	if x == nil {
		return nil, nil, errors.New("invalid compressed point")
	}
	return x, y, nil
}

func hashToP256(data []byte) (x, y *big.Int) {
	var buf [33]byte
	var counter uint32
	for {
		in := make([]byte, len(data)+4)
		copy(in, data)
		binary.BigEndian.PutUint32(in[len(data):], counter)
		h := sha256.Sum256(in)
		buf[0] = 0x02
		copy(buf[1:], h[:])
		if px, py := elliptic.UnmarshalCompressed(curve, buf[:]); px != nil {
			return px, py
		}
		buf[0] = 0x03
		if px, py := elliptic.UnmarshalCompressed(curve, buf[:]); px != nil {
			return px, py
		}
		counter++
	}
}

func appendU32BE(dst []byte, v uint32) []byte {
	var b [4]byte
	b[0] = byte(v >> 24)
	b[1] = byte(v >> 16)
	b[2] = byte(v >> 8)
	b[3] = byte(v)
	return append(dst, b[:]...)
}

func randomScalar(rng io.Reader) (*big.Int, error) {
	order := curve.Params().N
	for {
		d, err := rand.Int(rng, order)
		if err != nil {
			return nil, err
		}
		if d.Sign() > 0 {
			return d, nil
		}
	}
}

type scalar struct{ d *big.Int }

type BlindingKey struct{ s scalar }

func NewBlindingKey(rng io.Reader) (*BlindingKey, error) {
	d, err := randomScalar(rng)
	if err != nil {
		return nil, err
	}
	return &BlindingKey{s: scalar{d: d}}, nil
}

func (k *BlindingKey) Blind(data []byte) Point {
	x, y := hashToP256(data)
	rx, ry := curve.ScalarMult(x, y, k.s.d.Bytes())
	return Compress(rx, ry)
}

func (k *BlindingKey) Unblind(p Point) (Point, error) {
	x, y, err := Decompress(p)
	if err != nil {
		return nil, err
	}
	inv := new(big.Int).ModInverse(k.s.d, curve.Params().N)
	if inv == nil {
		return nil, errors.New("no modular inverse for blinding key")
	}
	rx, ry := curve.ScalarMult(x, y, inv.Bytes())
	return Compress(rx, ry), nil
}

type ServerKey struct{ s scalar }

func NewServerKey(rng io.Reader) (*ServerKey, error) {
	d, err := randomScalar(rng)
	if err != nil {
		return nil, err
	}
	return &ServerKey{s: scalar{d: d}}, nil
}

func (k *ServerKey) Apply(p Point) (Point, error) {
	x, y, err := Decompress(p)
	if err != nil {
		return nil, err
	}
	rx, ry := curve.ScalarMult(x, y, k.s.d.Bytes())
	return Compress(rx, ry), nil
}

func (k *ServerKey) Token(data []byte) Point {
	x, y := hashToP256(data)
	rx, ry := curve.ScalarMult(x, y, k.s.d.Bytes())
	return Compress(rx, ry)
}

func (k *ServerKey) KEK(p Point) []byte {
	return DeriveKEK(p)
}

func DeriveKEK(p Point) []byte {
	h := sha256.Sum256(p)
	return h[:]
}

func Seal(key, plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

func Open(key, blob []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(blob) < gcm.NonceSize() {
		return nil, errors.New("ciphertext too short")
	}
	return gcm.Open(nil, blob[:gcm.NonceSize()], blob[gcm.NonceSize():], nil)
}
