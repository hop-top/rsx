package manifest

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"hop.top/rsx/internal/model"
)

func init() {
	Register(&pythonScanner{})
}

type pythonScanner struct{}

func (s *pythonScanner) Name() string { return "pip" }

func (s *pythonScanner) Detect(dir string) ([]string, error) {
	path := filepath.Join(dir, "requirements.txt")
	if _, err := os.Stat(path); err == nil {
		return []string{path}, nil
	}
	return nil, nil
}

func (s *pythonScanner) Parse(path string) ([]model.DependencyRef, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var deps []model.DependencyRef
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "-r") {
			continue
		}
		// Basic parsing for name==version, name>=version, or just name
		parts := strings.FieldsFunc(line, func(r rune) bool {
			return r == '=' || r == '>' || r == '<' || r == '~' || r == ' '
		})
		if len(parts) > 0 {
			name := parts[0]
			version := ""
			if len(parts) > 1 {
				version = parts[1]
			}
			deps = append(deps, model.DependencyRef{
				Name:      name,
				Version:   version,
				Ecosystem: "pip",
			})
		}
	}
	return deps, scanner.Err()
}
