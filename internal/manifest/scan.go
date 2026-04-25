package manifest

import (
	"strings"

	"hop.top/rsx/internal/model"
)

// Scan orchestrates dependency discovery by iterating through all registered scanners.
func Scan(dir string) ([]string, []model.DependencyRef, error) {
	var manifests []string
	var deps []model.DependencyRef

	for _, scanner := range Scanners() {
		found, err := scanner.Detect(dir)
		if err != nil {
			return nil, nil, err
		}

		for _, path := range found {
			manifests = append(manifests, path)
			parsed, err := scanner.Parse(path)
			if err != nil {
				return manifests, deps, err
			}
			deps = append(deps, parsed...)
		}
	}

	return manifests, deps, nil
}

func stringify(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func guessRepoFromDependency(dep string) string {
	parts := strings.Split(dep, "/")
	if len(parts) >= 3 && strings.Contains(parts[0], ".") {
		return strings.Join(parts[:3], "/")
	}
	return ""
}
