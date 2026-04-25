package manifest

import (
	"os"
	"path/filepath"

	"golang.org/x/mod/modfile"

	"hop.top/rsx/internal/model"
)

func init() {
	Register(&goScanner{})
}

type goScanner struct{}

func (s *goScanner) Name() string { return "go" }

func (s *goScanner) Detect(dir string) ([]string, error) {
	path := filepath.Join(dir, "go.mod")
	if _, err := os.Stat(path); err == nil {
		return []string{path}, nil
	}
	return nil, nil
}

func (s *goScanner) Parse(path string) ([]model.DependencyRef, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	f, err := modfile.Parse(path, data, nil)
	if err != nil {
		return nil, err
	}
	deps := make([]model.DependencyRef, 0, len(f.Require))
	for _, req := range f.Require {
		deps = append(deps, model.DependencyRef{
			Name:      req.Mod.Path,
			Version:   req.Mod.Version,
			Ecosystem: "go",
			Repo:      guessRepoFromDependency(req.Mod.Path),
		})
	}
	return deps, nil
}
