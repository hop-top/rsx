package manifest

import (
	"encoding/xml"
	"os"
	"path/filepath"

	"hop.top/rsx/internal/model"
)

func init() {
	Register(&javaScanner{})
}

type javaScanner struct{}

func (s *javaScanner) Name() string { return "maven" }

func (s *javaScanner) Detect(dir string) ([]string, error) {
	path := filepath.Join(dir, "pom.xml")
	if _, err := os.Stat(path); err == nil {
		return []string{path}, nil
	}
	return nil, nil
}

type pomProject struct {
	Dependencies []pomDependency `xml:"dependencies>dependency"`
}

type pomDependency struct {
	GroupID    string `xml:"groupId"`
	ArtifactID string `xml:"artifactId"`
	Version    string `xml:"version"`
}

func (s *javaScanner) Parse(path string) ([]model.DependencyRef, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var project pomProject
	if err := xml.Unmarshal(data, &project); err != nil {
		return nil, err
	}

	var deps []model.DependencyRef
	for _, d := range project.Dependencies {
		id := d.GroupID + ":" + d.ArtifactID
		deps = append(deps, model.DependencyRef{
			Name:      id,
			Version:   d.Version,
			Ecosystem: "maven",
		})
	}
	return deps, nil
}
