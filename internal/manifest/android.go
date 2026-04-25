package manifest

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"

	"hop.top/rsx/internal/model"
)

func init() {
	Register(&androidScanner{})
}

type androidScanner struct{}

func (s *androidScanner) Name() string { return "android" }

func (s *androidScanner) Detect(dir string) ([]string, error) {
	var paths []string
	// Check for Groovy and Kotlin gradle files
	gradleFiles := []string{"build.gradle", "build.gradle.kts", "app/build.gradle", "app/build.gradle.kts"}
	for _, f := range gradleFiles {
		path := filepath.Join(dir, f)
		if _, err := os.Stat(path); err == nil {
			paths = append(paths, path)
		}
	}
	return paths, nil
}

var (
	// Matches: implementation 'com.google.code.gson:gson:2.8.6'
	// Matches: api "org.jetbrains.kotlin:kotlin-stdlib:1.9.0"
	gradleDepRegex = regexp.MustCompile(`(implementation|api|setup|classpath)\s+['"]([^'":]+):([^'":]+):([^'"]+)['"]`)
)

func (s *androidScanner) Parse(path string) ([]model.DependencyRef, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var deps []model.DependencyRef
	seen := make(map[string]struct{})
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		matches := gradleDepRegex.FindStringSubmatch(line)
		if len(matches) == 5 {
			group := matches[2]
			name := matches[3]
			version := matches[4]
			id := group + ":" + name
			if _, ok := seen[id]; !ok {
				seen[id] = struct{}{}
				deps = append(deps, model.DependencyRef{
					Name:      id,
					Version:   version,
					Ecosystem: "maven",
				})
			}
		}
	}
	return deps, scanner.Err()
}
