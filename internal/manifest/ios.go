package manifest

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"hop.top/rsx/internal/model"
)

func init() {
	Register(&iosScanner{})
}

type iosScanner struct{}

func (s *iosScanner) Name() string { return "ios" }

func (s *iosScanner) Detect(dir string) ([]string, error) {
	var paths []string
	// CocoaPods
	podPath := filepath.Join(dir, "Podfile.lock")
	if _, err := os.Stat(podPath); err == nil {
		paths = append(paths, podPath)
	}
	// Swift Package Manager
	spmPath := filepath.Join(dir, "Package.resolved")
	if _, err := os.Stat(spmPath); err == nil {
		paths = append(paths, spmPath)
	}
	return paths, nil
}

func (s *iosScanner) Parse(path string) ([]model.DependencyRef, error) {
	if strings.HasSuffix(path, "Podfile.lock") {
		return s.parsePods(path)
	}
	if strings.HasSuffix(path, "Package.resolved") {
		return s.parseSPM(path)
	}
	return nil, nil
}

func (s *iosScanner) parsePods(path string) ([]model.DependencyRef, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var deps []model.DependencyRef
	scanner := bufio.NewScanner(file)
	inPods := false

	for scanner.Scan() {
		line := scanner.Text()
		if line == "PODS:" {
			inPods = true
			continue
		}
		if inPods && line != "" && !strings.HasPrefix(line, "  ") {
			break
		}
		if inPods && strings.HasPrefix(line, "  - ") {
			// Format: "  - Name (Version)" or "  - Name/Subspec (Version)"
			content := strings.TrimPrefix(line, "  - ")
			parts := strings.Split(content, " ")
			if len(parts) >= 2 {
				name := parts[0]
				version := strings.Trim(parts[1], "()")
				deps = append(deps, model.DependencyRef{
					Name:      name,
					Version:   version,
					Ecosystem: "cocoapods",
				})
			}
		}
	}
	return deps, scanner.Err()
}

func (s *iosScanner) parseSPM(path string) ([]model.DependencyRef, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// Try V2 format first
	var v2 struct {
		Pins []struct {
			Identity string `json:"identity"`
			Location string `json:"location"`
			State    struct {
				Version string `json:"version"`
			} `json:"state"`
		} `json:"pins"`
	}
	if err := json.Unmarshal(data, &v2); err == nil && len(v2.Pins) > 0 {
		var deps []model.DependencyRef
		for _, pin := range v2.Pins {
			deps = append(deps, model.DependencyRef{
				Name:      pin.Identity,
				Version:   pin.State.Version,
				Ecosystem: "swift",
				Repo:      pin.Location,
			})
		}
		return deps, nil
	}

	// Fallback to V1 format
	var v1 struct {
		Object struct {
			Pins []struct {
				Package    string `json:"package"`
				Repository string `json:"repositoryURL"`
				State      struct {
					Version string `json:"version"`
				} `json:"state"`
			} `json:"pins"`
		} `json:"object"`
	}
	if err := json.Unmarshal(data, &v1); err == nil {
		var deps []model.DependencyRef
		for _, pin := range v1.Object.Pins {
			deps = append(deps, model.DependencyRef{
				Name:      pin.Package,
				Version:   pin.State.Version,
				Ecosystem: "swift",
				Repo:      pin.Repository,
			})
		}
		return deps, nil
	}

	return nil, nil
}
