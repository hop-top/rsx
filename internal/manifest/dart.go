package manifest

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"hop.top/rsx/internal/model"
)

func init() {
	Register(&dartScanner{})
}

type dartScanner struct{}

func (s *dartScanner) Name() string { return "dart" }

func (s *dartScanner) Detect(dir string) ([]string, error) {
	path := filepath.Join(dir, "pubspec.lock")
	if _, err := os.Stat(path); err == nil {
		return []string{path}, nil
	}
	return nil, nil
}

type pubspecLock struct {
	Packages map[string]struct {
		Version string `yaml:"version"`
	} `yaml:"packages"`
}

func (s *dartScanner) Parse(path string) ([]model.DependencyRef, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var lock pubspecLock
	if err := yaml.Unmarshal(data, &lock); err != nil {
		return nil, err
	}

	var deps []model.DependencyRef
	for name, p := range lock.Packages {
		deps = append(deps, model.DependencyRef{
			Name:      name,
			Version:   p.Version,
			Ecosystem: "pub",
		})
	}
	return deps, nil
}
