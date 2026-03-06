package cache

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"hop.top/rsx/internal/model"
)

type Store struct {
	db  *sql.DB
	ttl time.Duration
}

func Open(path string, ttl time.Duration) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	s := &Store{db: db, ttl: ttl}
	if err := s.migrate(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
create table if not exists analyses (
  slug text primary key,
  observed_at text not null,
  payload text not null
);`)
	return err
}

func (s *Store) Get(ctx context.Context, slug string) (model.AnalysisResult, bool, error) {
	var out model.AnalysisResult
	row := s.db.QueryRowContext(ctx, `select observed_at, payload from analyses where slug = ?`, slug)
	var observed string
	var payload string
	if err := row.Scan(&observed, &payload); err != nil {
		if err == sql.ErrNoRows {
			return out, false, nil
		}
		return out, false, err
	}
	ts, err := time.Parse(time.RFC3339, observed)
	if err != nil {
		return out, false, err
	}
	if time.Since(ts) > s.ttl {
		return out, false, nil
	}
	if err := json.Unmarshal([]byte(payload), &out); err != nil {
		return out, false, err
	}
	return out, true, nil
}

func (s *Store) Put(ctx context.Context, slug string, result model.AnalysisResult) error {
	data, err := json.Marshal(result)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `insert into analyses (slug, observed_at, payload) values (?, ?, ?)
on conflict(slug) do update set observed_at = excluded.observed_at, payload = excluded.payload`,
		slug, time.Now().UTC().Format(time.RFC3339), string(data))
	return err
}

func (s *Store) List(ctx context.Context) ([]model.AnalysisResult, error) {
	rows, err := s.db.QueryContext(ctx, `select payload from analyses order by observed_at desc`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.AnalysisResult
	for rows.Next() {
		var payload string
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		var item model.AnalysisResult
		if err := json.Unmarshal([]byte(payload), &item); err == nil {
			out = append(out, item)
		}
	}
	return out, rows.Err()
}
