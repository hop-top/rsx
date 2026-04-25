package manifest

import (
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"

	"hop.top/rsx/internal/model"
)

func init() {
	Register(&cargoScanner{})
}

type cargoScanner struct{}

func (s *cargoScanner) Name() string { return "cargo" }

func (s *cargoScanner) Detect(dir string) ([]string, error) {
	path := filepath.Join(dir, "Cargo.toml")
	if _, err := os.Stat(path); err == nil {
		return []string{path}, nil
	}
	return nil, nil
}

func (s *cargoScanner) Parse(path string) ([]model.DependencyRef, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var payload struct {
		Dependencies map[string]any `toml:"dependencies"`
	}
	if err := toml.Unmarshal(data, &payload); err != nil {
		return nil, err
	}
	var deps []model.DependencyRef
	for name, raw := range payload.Dependencies {
		deps = append(deps, model.DependencyRef{
			Name:      name,
			Version:   stringify(raw),
			Ecosystem: "cargo",
		})
	}
	return deps, nil
}
