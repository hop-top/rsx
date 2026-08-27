package cli

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
)

var (
	buildOnce sync.Once
	buildBin  string
	buildErr  error
)

// buildRSX compiles the real binary once per test run. Exit codes must
// be asserted on a built binary: `go run` collapses every child failure
// to exit 1 and masks the code under test.
func buildRSX(t *testing.T) string {
	t.Helper()
	buildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "rsx-bin-*")
		if err != nil {
			buildErr = err
			return
		}
		buildBin = filepath.Join(dir, "rsx")
		cmd := exec.Command("go", "build", "-buildvcs=false", "-o", buildBin, "./cmd/rsx")
		cmd.Dir = "../.."
		if out, err := cmd.CombinedOutput(); err != nil {
			buildErr = errors.New("go build: " + err.Error() + "\n" + string(out))
		}
	})
	if buildErr != nil {
		t.Fatal(buildErr)
	}
	return buildBin
}

// TestBinaryExitCodes asserts the process exit codes emitted by the
// built binary. Structured error envelopes carry exit_code in their
// JSON rendering; the process exit must agree with it. Errors without
// an envelope (cobra parse errors such as unknown flags or commands)
// stay at the generic 1 — kit's own default for unstructured failures.
func TestBinaryExitCodes(t *testing.T) {
	bin := buildRSX(t)

	tests := []struct {
		name string
		args []string
		want int
	}{
		{"success exits 0", []string{"status"}, 0},
		{"unknown flag exits 1", []string{"--definitely-bogus-flag"}, 1},
		{"unknown command exits 1", []string{"frobnicate-nonsense"}, 1},
		{
			// --policy without a wired loader yields a USAGE envelope
			// (exit_code 2 in --format json); the process must exit 2,
			// not the collapsed 1.
			"coded usage envelope exits 2",
			[]string{"status", "--policy", "no-such-policy"},
			2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			cmd := exec.Command(bin, tt.args...)
			cmd.Env = append(os.Environ(),
				"HOME="+home,
				"XDG_CONFIG_HOME="+filepath.Join(home, ".config"),
				"XDG_CACHE_HOME="+filepath.Join(home, ".cache"),
				"XDG_STATE_HOME="+filepath.Join(home, ".state"),
				"XDG_DATA_HOME="+filepath.Join(home, ".data"),
			)
			out, err := cmd.CombinedOutput()
			got := 0
			if err != nil {
				var exitErr *exec.ExitError
				if !errors.As(err, &exitErr) {
					t.Fatalf("running %v: %v\n%s", tt.args, err, out)
				}
				got = exitErr.ExitCode()
			}
			if got != tt.want {
				t.Fatalf("rsx %v exited %d, want %d\noutput:\n%s", tt.args, got, tt.want, out)
			}
		})
	}
}
