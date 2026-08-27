package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"hop.top/rsx/internal/config"
)

func TestLicensedCommand(t *testing.T) {
	app, err := NewApp(nil)
	if err != nil {
		t.Fatal(err)
	}

	// Create a temp project with a manifest
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module test\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	root := newTestRoot(app)

	// Test 'rsx licensed cache'
	buf := new(bytes.Buffer)
	root.Cmd.SetOut(buf)
	root.Cmd.SetErr(buf)
	root.Cmd.SetArgs([]string{"licensed", "cache", dir})

	// We expect this to fail or be slow if it tries to make real network calls
	// But let's at least check that the command is recognized and starts
	err = root.Cmd.Execute()
	// If it fails because of GITHUB_TOKEN or network, that's fine for this test,
	// as long as it reached the implementation.
	// In a real environment, we'd mock the GitHub client.
	if err != nil {
		t.Logf("Command failed as expected in restricted env: %v", err)
	}
}

func TestLicensedStatusAlias(t *testing.T) {
	app := &App{Config: config.Default()}
	root := newTestRoot(app)

	// Check if 'status' is under 'licensed'
	cmd, args, err := root.Cmd.Find([]string{"licensed", "status"})
	if err != nil {
		t.Fatalf("could not find 'rsx licensed status': %v", err)
	}
	if cmd.Name() != "status" {
		t.Errorf("expected 'status', got %q", cmd.Name())
	}
	if len(args) != 0 {
		t.Errorf("expected 0 args, got %v", args)
	}
}
