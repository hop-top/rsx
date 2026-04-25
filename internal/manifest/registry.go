package manifest

import (
	"hop.top/rsx/internal/model"
)

// Scanner defines the interface for ecosystem-specific dependency discovery.
type Scanner interface {
	// Name returns the identifier for this scanner (e.g., "npm", "go").
	Name() string
	// Detect checks if the given directory contains manifests this scanner can handle.
	// It returns a list of absolute paths to the manifest files found.
	Detect(dir string) ([]string, error)
	// Parse takes a manifest file path and returns the list of dependencies.
	Parse(path string) ([]model.DependencyRef, error)
}

var registry []Scanner

// Register adds a new scanner to the global registry.
func Register(s Scanner) {
	registry = append(registry, s)
}

// Scanners returns all registered scanners.
func Scanners() []Scanner {
	return registry
}
