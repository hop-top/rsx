package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hop.top/rsx/internal/config"
)

// runConfigSubcommand executes `rsx config <args...>` against a fresh
// command tree and returns stdout plus the execution error.
func runConfigSubcommand(t *testing.T, args ...string) (string, error) {
	t.Helper()
	cmd := newConfigCmd(&App{})
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs(args)
	err := cmd.Execute()
	return buf.String(), err
}

func TestConfigPathReportsLoadedFile(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	cfgDir := filepath.Join(tmp, "rsx")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(cfgDir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte("default_mode: deep\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// config.Load must actually read this file...
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	if cfg.DefaultMode != "deep" {
		t.Fatalf("config.Load did not read %s: DefaultMode = %q", cfgPath, cfg.DefaultMode)
	}

	// ...and `config path` must report the very same file.
	out, err := runConfigSubcommand(t, "path")
	if err != nil {
		t.Fatalf("config path: %v (output %q)", err, out)
	}
	if got := strings.TrimSpace(out); got != cfgPath {
		t.Fatalf("config path = %q, want %q (the file config.Load reads)", got, cfgPath)
	}
}

func TestConfigPathsListsLoadChain(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	cfgPath := filepath.Join(tmp, "rsx", "config.yaml")

	out, err := runConfigSubcommand(t, "paths")
	if err != nil {
		t.Fatalf("config paths: %v", err)
	}
	if !strings.Contains(out, cfgPath) {
		t.Fatalf("config paths output %q does not mention the user config path %q", out, cfgPath)
	}
}

func TestConfigPathErrorsWithoutConfigFile(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	out, err := runConfigSubcommand(t, "path")
	if err == nil {
		t.Fatalf("config path succeeded (%q), want no-config error", out)
	}
}
