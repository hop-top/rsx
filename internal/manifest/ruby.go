package manifest

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"hop.top/rsx/internal/model"
)

func init() {
	Register(&rubyScanner{})
}

type rubyScanner struct{}

func (s *rubyScanner) Name() string { return "bundler" }

func (s *rubyScanner) Detect(dir string) ([]string, error) {
	path := filepath.Join(dir, "Gemfile.lock")
	if _, err := os.Stat(path); err == nil {
		return []string{path}, nil
	}
	return nil, nil
}

func (s *rubyScanner) Parse(path string) ([]model.DependencyRef, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var deps []model.DependencyRef
	scanner := bufio.NewScanner(file)
	inSpecs := false

	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "specs:" {
			inSpecs = true
			continue
		}
		if inSpecs && line != "" && !strings.HasPrefix(line, "    ") && !strings.HasPrefix(line, "  ") {
			inSpecs = false
		}

		if inSpecs && strings.HasPrefix(line, "    ") && !strings.HasPrefix(line, "      ") {
			parts := strings.Fields(strings.TrimSpace(line))
			if len(parts) >= 2 {
				name := parts[0]
				version := strings.Trim(parts[1], "()")
				deps = append(deps, model.DependencyRef{
					Name:      name,
					Version:   version,
					Ecosystem: "rubygems",
				})
			}
		}
	}
	return deps, scanner.Err()
}
