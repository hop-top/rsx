package manifest

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"hop.top/rsx/internal/model"
)

func init() {
	Register(&zigScanner{})
}

type zigScanner struct{}

func (s *zigScanner) Name() string { return "zig" }

func (s *zigScanner) Detect(dir string) ([]string, error) {
	path := filepath.Join(dir, "build.zig.zon")
	if _, err := os.Stat(path); err == nil {
		return []string{path}, nil
	}
	return nil, nil
}

func (s *zigScanner) Parse(path string) ([]model.DependencyRef, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var deps []model.DependencyRef
	scanner := bufio.NewScanner(file)
	inDeps := false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, ".dependencies") {
			inDeps = true
			continue
		}
		if inDeps && strings.HasPrefix(line, "}") {
			inDeps = false
			continue
		}
		if inDeps && strings.HasPrefix(line, ".") && strings.Contains(line, "= .{") {
			// Basic name extraction: .name = .{ ... }
			name := strings.TrimSpace(strings.Split(line, "=")[0])
			name = strings.TrimPrefix(name, ".")
			deps = append(deps, model.DependencyRef{
				Name:      name,
				Ecosystem: "zig",
			})
		}
	}
	return deps, scanner.Err()
}
