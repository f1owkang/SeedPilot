package store

import (
	"context"
	"time"
)

const (
	StatusMatched = "matched"
	StatusPushed  = "pushed"
	StatusFailed  = "failed"
	StatusSkipped = "skipped"

	SourceLocal   = "local"
	SourceNetwork = "network"
)

type ReseedResult struct {
	InfoHash    string    `json:"info_hash"`
	Source      string    `json:"source"`
	MatchedHash string    `json:"matched_hash"`
	Title       string    `json:"title"`
	SizeBytes   int64     `json:"size_bytes"`
	Status      string    `json:"status"`
	Message     string    `json:"message"`
	CreatedAt   time.Time `json:"created_at"`
}

func (s *Store) UpsertResult(ctx context.Context, r ReseedResult) error {
	const q = `INSERT INTO reseed_results (info_hash, source, matched_hash, title, size_bytes, status, message)
	           VALUES (?, ?, ?, ?, ?, ?, ?)
	           ON CONFLICT(info_hash, matched_hash) DO UPDATE SET
	           status = excluded.status, message = excluded.message`
	_, err := s.db.ExecContext(ctx, q, r.InfoHash, r.Source, r.MatchedHash, r.Title, r.SizeBytes, r.Status, r.Message)
	return err
}

type ResultsQuery struct {
	Status string
	Limit  int
	Offset int
}

func normalizeResultsQuery(q ResultsQuery) ResultsQuery {
	switch q.Status {
	case StatusPushed, StatusFailed, StatusSkipped, StatusMatched:
	default:
		q.Status = ""
	}
	if q.Limit <= 0 {
		q.Limit = 50
	}
	if q.Limit > 200 {
		q.Limit = 200
	}
	if q.Offset < 0 {
		q.Offset = 0
	}
	return q
}

func (s *Store) ListResults(ctx context.Context, q ResultsQuery) ([]ReseedResult, int, error) {
	q = normalizeResultsQuery(q)
	where := ""
	args := []any{}
	if q.Status != "" {
		where = " WHERE status = ?"
		args = append(args, q.Status)
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT info_hash, source, matched_hash, title, size_bytes, status, message, created_at
		 FROM reseed_results`+where+` ORDER BY id DESC LIMIT ? OFFSET ?`,
		append(append([]any{}, args...), q.Limit, q.Offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []ReseedResult
	for rows.Next() {
		var r ReseedResult
		if err := rows.Scan(&r.InfoHash, &r.Source, &r.MatchedHash, &r.Title, &r.SizeBytes, &r.Status, &r.Message, &r.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reseed_results`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

func (s *Store) CountByStatus(ctx context.Context) (map[string]int, error) {
	const q = `SELECT status, COUNT(*) FROM reseed_results GROUP BY status`
	rows, err := s.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := map[string]int{}
	for rows.Next() {
		var st string
		var n int
		if err := rows.Scan(&st, &n); err != nil {
			return nil, err
		}
		counts[st] = n
	}
	return counts, rows.Err()
}
