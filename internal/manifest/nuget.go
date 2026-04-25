package manifest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"hop.top/rsx/internal/model"
)

func init() {
	Register(&nugetScanner{})
}

type nugetScanner struct{}

func (s *nugetScanner) Name() string { return "nuget" }

func (s *nugetScanner) Detect(dir string) ([]string, error) {
	var paths []string
	// Check root
	rootPath := filepath.Join(dir, "project.assets.json")
	if _, err := os.Stat(rootPath); err == nil {
		paths = append(paths, rootPath)
	}
	// Check obj directory (encapsulated logic)
	objPath := filepath.Join(dir, "obj", "project.assets.json")
	if _, err := os.Stat(objPath); err == nil {
		paths = append(paths, objPath)
	}
	return paths, nil
}

func (s *nugetScanner) Parse(path string) ([]model.DependencyRef, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var payload struct {
		Targets map[string]map[string]struct {
			Type string `json:"type"`
		} `json:"targets"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}
	var deps []model.DependencyRef
	seen := make(map[string]struct{})
	for _, target := range payload.Targets {
		for id, info := range target {
			if info.Type != "package" {
				continue
			}
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			parts := strings.Split(id, "/")
			if len(parts) == 2 {
				deps = append(deps, model.DependencyRef{
					Name:      parts[0],
					Version:   parts[1],
					Ecosystem: "nuget",
				})
			}
		}
	}
	return deps, nil
}
