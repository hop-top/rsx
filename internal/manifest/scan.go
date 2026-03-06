package manifest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"golang.org/x/mod/modfile"

	"hop.top/rsx/internal/model"
)

func Scan(path string) ([]string, []model.DependencyRef, error) {
	var manifests []string
	var deps []model.DependencyRef

	if entries, err := os.ReadDir(path); err == nil {
		for _, entry := range entries {
			switch entry.Name() {
			case "go.mod":
				manifests = append(manifests, filepath.Join(path, entry.Name()))
				found, err := parseGoMod(filepath.Join(path, entry.Name()))
				if err != nil {
					return manifests, deps, err
				}
				deps = append(deps, found...)
			case "package.json":
				manifests = append(manifests, filepath.Join(path, entry.Name()))
				found, err := parsePackageJSON(filepath.Join(path, entry.Name()))
				if err != nil {
					return manifests, deps, err
				}
				deps = append(deps, found...)
			case "Cargo.toml":
				manifests = append(manifests, filepath.Join(path, entry.Name()))
				found, err := parseCargo(filepath.Join(path, entry.Name()))
				if err != nil {
					return manifests, deps, err
				}
				deps = append(deps, found...)
			}
		}
	}
	return manifests, deps, nil
}

func parseGoMod(path string) ([]model.DependencyRef, error) {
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

func parsePackageJSON(path string) ([]model.DependencyRef, error) {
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

func parseCargo(path string) ([]model.DependencyRef, error) {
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

func stringify(v any) string {
	switch value := v.(type) {
	case string:
		return value
	default:
		return ""
	}
}

func guessRepoFromDependency(dep string) string {
	parts := strings.Split(dep, "/")
	if len(parts) >= 3 && strings.Contains(parts[0], ".") {
		return strings.Join(parts[:3], "/")
	}
	return ""
}
