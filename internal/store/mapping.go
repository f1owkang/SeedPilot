package store

import (
	"context"
	"time"
)

type MappingRecord struct {
	HashA     string    `json:"hash_a"`
	HashB     string    `json:"hash_b"`
	SizeBytes int64     `json:"size_bytes"`
	Title     string    `json:"title"`
	Sig       []byte    `json:"sig"`
	FirstSeen time.Time `json:"first_seen"`
}

func (s *Store) UpsertMapping(ctx context.Context, m MappingRecord) (bool, error) {
	const q = `INSERT INTO mapping_records (hash_a, hash_b, size_bytes, title, sig)
	           VALUES (?, ?, ?, ?, ?)
	           ON CONFLICT(hash_a, hash_b) DO NOTHING`
	sig := m.Sig
	if sig == nil {
		sig = []byte{}
	}
	res, err := s.db.ExecContext(ctx, q, m.HashA, m.HashB, m.SizeBytes, m.Title, sig)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (s *Store) CountMappings(ctx context.Context) (int, error) {
	const q = `SELECT COUNT(*) FROM mapping_records`
	var n int
	if err := s.db.QueryRowContext(ctx, q).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

func (s *Store) ListMappings(ctx context.Context, limit int) ([]MappingRecord, error) {
	const q = `SELECT hash_a, hash_b, size_bytes, title, sig, first_seen
	           FROM mapping_records ORDER BY rowid DESC LIMIT ?`
	rows, err := s.db.QueryContext(ctx, q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MappingRecord
	for rows.Next() {
		var m MappingRecord
		if err := rows.Scan(&m.HashA, &m.HashB, &m.SizeBytes, &m.Title, &m.Sig, &m.FirstSeen); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
