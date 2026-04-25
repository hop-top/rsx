package manifest

import (
	"encoding/json"
	"os"
	"path/filepath"

	"hop.top/rsx/internal/model"
)

func init() {
	Register(&phpScanner{})
}

type phpScanner struct{}

func (s *phpScanner) Name() string { return "composer" }

func (s *phpScanner) Detect(dir string) ([]string, error) {
	path := filepath.Join(dir, "composer.lock")
	if _, err := os.Stat(path); err == nil {
		return []string{path}, nil
	}
	return nil, nil
}

func (s *phpScanner) Parse(path string) ([]model.DependencyRef, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var payload struct {
		Packages    []composerPkg `json:"packages"`
		PackagesDev []composerPkg `json:"packages-dev"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}

	var deps []model.DependencyRef
	for _, p := range payload.Packages {
		deps = append(deps, model.DependencyRef{Name: p.Name, Version: p.Version, Ecosystem: "packagist"})
	}
	for _, p := range payload.PackagesDev {
		deps = append(deps, model.DependencyRef{Name: p.Name, Version: p.Version, Ecosystem: "packagist"})
	}
	return deps, nil
}

type composerPkg struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}
