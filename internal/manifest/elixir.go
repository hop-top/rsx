package manifest

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"hop.top/rsx/internal/model"
)

func init() {
	Register(&elixirScanner{})
}

type elixirScanner struct{}

func (s *elixirScanner) Name() string { return "elixir" }

func (s *elixirScanner) Detect(dir string) ([]string, error) {
	path := filepath.Join(dir, "mix.lock")
	if _, err := os.Stat(path); err == nil {
		return []string{path}, nil
	}
	return nil, nil
}

var (
	// Matches: "phoenix": {:hex, :phoenix, "1.7.10", ...}
	mixLockRegex = regexp.MustCompile(`"([^"]+)":\s*{:[^,]+,\s*:[^,]+,\s*"([^"]+)"`)
)

func (s *elixirScanner) Parse(path string) ([]model.DependencyRef, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var deps []model.DependencyRef
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		matches := mixLockRegex.FindStringSubmatch(line)
		if len(matches) == 3 {
			deps = append(deps, model.DependencyRef{
				Name:      matches[1],
				Version:   matches[2],
				Ecosystem: "hex",
			})
		}
	}
	return deps, scanner.Err()
}
