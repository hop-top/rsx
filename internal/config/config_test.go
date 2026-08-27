package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolvedPathsMatchesLoadOptions(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	opts := configOptions()
	chain := ResolvedPaths()
	if len(chain) == 0 {
		t.Fatal("ResolvedPaths returned an empty chain")
	}

	// Every rung must correspond to a slot Load actually consults.
	consulted := map[string]bool{}
	for _, p := range []string{opts.SystemConfigPath, opts.UserConfigPath, opts.ProjectConfigPath} {
		if p != "" {
			consulted[p] = true
		}
	}
	for _, r := range chain {
		if !consulted[r.Path] {
			t.Errorf("ResolvedPaths reports %q (source %s) which Load never consults", r.Path, r.Source)
		}
	}

	// The user rung must be present and match Options.UserConfigPath.
	var userPath string
	for _, r := range chain {
		if r.Source == "user" {
			userPath = r.Path
		}
	}
	if userPath != opts.UserConfigPath {
		t.Fatalf("user rung = %q, want Options.UserConfigPath %q", userPath, opts.UserConfigPath)
	}
}

func TestResolvedPathsExistsTracksFile(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	existsFor := func() bool {
		for _, r := range ResolvedPaths() {
			if r.Source == "user" {
				return r.Exists
			}
		}
		t.Fatal("no user rung in chain")
		return false
	}

	if existsFor() {
		t.Fatal("user rung reports Exists before any file was written")
	}

	path := configOptions().UserConfigPath
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("default_mode: quick\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if !existsFor() {
		t.Fatal("user rung does not report Exists after the file was written")
	}
}
