package manifest

import (
	"encoding/json"
	"os"
	"path/filepath"

	"hop.top/rsx/internal/model"
)

func init() {
	Register(&cppScanner{})
}

type cppScanner struct{}

func (s *cppScanner) Name() string { return "cpp" }

func (s *cppScanner) Detect(dir string) ([]string, error) {
	path := filepath.Join(dir, "vcpkg.json")
	if _, err := os.Stat(path); err == nil {
		return []string{path}, nil
	}
	return nil, nil
}

func (s *cppScanner) Parse(path string) ([]model.DependencyRef, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var payload struct {
		Dependencies []any `json:"dependencies"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}

	var deps []model.DependencyRef
	for _, d := range payload.Dependencies {
		switch v := d.(type) {
		case string:
			deps = append(deps, model.DependencyRef{Name: v, Ecosystem: "vcpkg"})
		case map[string]any:
			if name, ok := v["name"].(string); ok {
				deps = append(deps, model.DependencyRef{Name: name, Ecosystem: "vcpkg"})
			}
		}
	}
	return deps, nil
}
