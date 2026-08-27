package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"hop.top/kit/go/storage/kv/sqlite"
	"hop.top/rsx/internal/model"
)

type Store struct {
	kv  *sqlite.Store
	ttl time.Duration
}

func Open(path string, ttl time.Duration) (*Store, error) {
	if path != ":memory:" {
		if err := backupDB(path); err != nil {
			return nil, fmt.Errorf("cache: backup: %w", err)
		}
	}

	kv, err := sqlite.New(path)
	if err != nil {
		return nil, err
	}
	return &Store{kv: kv, ttl: ttl}, nil
}

func backupDB(path string) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil
	}

	dbDir := filepath.Dir(path)
	backupDir := filepath.Join(dbDir, ".dbs")
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		return err
	}

	timestamp := time.Now().Format("20060102-150405")
	backupPath := filepath.Join(backupDir, fmt.Sprintf("cache.%s.bak", timestamp))

	src, err := os.Open(path)
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.Create(backupPath)
	if err != nil {
		return err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return err
	}
	return nil
}

func (s *Store) Get(ctx context.Context, slug string) (model.AnalysisResult, bool, error) {
	var out model.AnalysisResult
	data, ok, err := s.kv.Get(ctx, slug)
	if err != nil || !ok {
		return out, ok, err
	}

	if err := json.Unmarshal(data, &out); err != nil {
		return out, false, err
	}
	return out, true, nil
}

func (s *Store) Put(ctx context.Context, slug string, result model.AnalysisResult) error {
	data, err := json.Marshal(result)
	if err != nil {
		return err
	}
	return s.kv.PutWithTTL(ctx, slug, data, s.ttl)
}

func (s *Store) List(ctx context.Context) ([]model.AnalysisResult, error) {
	keys, err := s.kv.List(ctx, "")
	if err != nil {
		return nil, err
	}

	var out []model.AnalysisResult
	for _, key := range keys {
		data, ok, err := s.kv.Get(ctx, key)
		if err != nil || !ok {
			continue
		}
		var item model.AnalysisResult
		if err := json.Unmarshal(data, &item); err == nil {
			out = append(out, item)
		}
	}
	return out, nil
}

func (s *Store) Close() error {
	return s.kv.Close()
}
