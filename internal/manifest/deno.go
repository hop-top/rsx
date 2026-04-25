package manifest

import (
	"encoding/json"
	"os"
	"path/filepath"

	"hop.top/rsx/internal/model"
)

func init() {
	Register(&denoScanner{})
}

type denoScanner struct{}

func (s *denoScanner) Name() string { return "deno" }

func (s *denoScanner) Detect(dir string) ([]string, error) {
	path := filepath.Join(dir, "deno.json")
	if _, err := os.Stat(path); err == nil {
		return []string{path}, nil
	}
	return nil, nil
}

func (s *denoScanner) Parse(path string) ([]model.DependencyRef, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var payload struct {
		Imports map[string]string `json:"imports"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}

	var deps []model.DependencyRef
	for name, url := range payload.Imports {
		deps = append(deps, model.DependencyRef{
			Name:      name,
			Version:   url, // Version is often embedded in the URL in Deno
			Ecosystem: "deno",
		})
	}
	return deps, nil
}
