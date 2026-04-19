package security

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// stubScorecard creates a script that sleeps forever, simulating a
// hanging scorecard binary. Returns cleanup func.
func stubScorecard(t *testing.T) func() {
	t.Helper()
	dir := t.TempDir()
	name := "scorecard"
	script := "#!/bin/sh\nsleep 999\n"
	if runtime.GOOS == "windows" {
		name = "scorecard.bat"
		script = "@ping -n 999 127.0.0.1 >nul\n"
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	orig := os.Getenv("PATH")
	os.Setenv("PATH", dir+string(os.PathListSeparator)+orig)
	// verify stub is found
	if _, err := exec.LookPath("scorecard"); err != nil {
		os.Setenv("PATH", orig)
		t.Fatal("stub scorecard not found on PATH")
	}
	return func() { os.Setenv("PATH", orig) }
}

func TestCollect_RespectsTimeout(t *testing.T) {
	cleanup := stubScorecard(t)
	defer cleanup()

	sc := ScorecardCollector{Timeout: 1 * time.Second}
	start := time.Now()
	_, err := sc.Collect(context.Background(), "https://github.com/example/repo")
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("expected error from killed scorecard stub")
	}
	// 1s timeout + 2s WaitDelay + 2s margin
	if elapsed > 5*time.Second {
		t.Fatalf("Collect took %v; expected ≤ 5s (1s timeout + 2s wait delay + margin)", elapsed)
	}
}

func TestCollect_NotInstalled(t *testing.T) {
	orig := os.Getenv("PATH")
	os.Setenv("PATH", t.TempDir()) // empty dir — no scorecard
	defer os.Setenv("PATH", orig)

	sc := ScorecardCollector{}
	checks, err := sc.Collect(context.Background(), "https://github.com/example/repo")
	if err != nil {
		t.Fatalf("expected nil error when scorecard missing, got: %v", err)
	}
	if checks != nil {
		t.Fatalf("expected nil checks when scorecard missing, got: %v", checks)
	}
}

func TestFilterEnv(t *testing.T) {
	env := filterEnv("GITHUB_TOKEN")
	for _, e := range env {
		if strings.HasPrefix(e, "GITHUB_TOKEN=") {
			t.Fatal("GITHUB_TOKEN should have been filtered")
		}
	}
}
