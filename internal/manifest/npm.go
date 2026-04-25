package manifest

import (
	"encoding/json"
	"os"
	"path/filepath"

	"hop.top/rsx/internal/model"
)

func init() {
	Register(&npmScanner{})
}

type npmScanner struct{}

func (s *npmScanner) Name() string { return "npm" }

func (s *npmScanner) Detect(dir string) ([]string, error) {
	path := filepath.Join(dir, "package.json")
	if _, err := os.Stat(path); err == nil {
		return []string{path}, nil
	}
	return nil, nil
}

func (s *npmScanner) Parse(path string) ([]model.DependencyRef, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var payload struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}
	var deps []model.DependencyRef
	for name, version := range payload.Dependencies {
		deps = append(deps, model.DependencyRef{Name: name, Version: version, Ecosystem: "npm"})
	}
	for name, version := range payload.DevDependencies {
		deps = append(deps, model.DependencyRef{Name: name, Version: version, Ecosystem: "npm"})
	}
	return deps, nil
}
