package config

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// unsetEnv removes name for the duration of the test, restoring the
// original value afterwards via t.Setenv's cleanup. Plain t.Setenv
// (name, "") is not enough: an empty-but-set variable still shadows
// the stored value through the env read-through.
func unsetEnv(t *testing.T, name string) {
	t.Helper()
	t.Setenv(name, "sentinel")
	if err := os.Unsetenv(name); err != nil {
		t.Fatal(err)
	}
}

func TestOpenSecretsDefaultRoundTrip(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)
	unsetEnv(t, "GITHUB_TOKEN")

	store, err := OpenSecrets(Default())
	if err != nil {
		t.Fatalf("OpenSecrets: %v", err)
	}

	ctx := context.Background()
	if err := store.Set(ctx, "GITHUB_TOKEN", []byte("tok123")); err != nil {
		t.Fatalf("Set: %v", err)
	}
	got, err := store.Get(ctx, "GITHUB_TOKEN")
	if err != nil {
		t.Fatalf("Get after Set: %v", err)
	}
	if string(got.Value) != "tok123" {
		t.Fatalf("round-trip value = %q, want %q", got.Value, "tok123")
	}

	// The write must land under the rsx config dir with 0600.
	path := filepath.Join(tmp, "rsx", "secrets", "GITHUB_TOKEN")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stored secret file: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("stored secret perms = %o, want 0600", perm)
	}
}

func TestOpenSecretsEnvReadThrough(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)
	t.Setenv("GITHUB_TOKEN", "from-env")

	store, err := OpenSecrets(Default())
	if err != nil {
		t.Fatalf("OpenSecrets: %v", err)
	}

	ctx := context.Background()

	// Nothing stored yet: env value must be readable (existing
	// env-token users keep working).
	got, err := store.Get(ctx, "GITHUB_TOKEN")
	if err != nil {
		t.Fatalf("Get from env: %v", err)
	}
	if string(got.Value) != "from-env" {
		t.Fatalf("env read-through = %q, want %q", got.Value, "from-env")
	}

	// Env stays authoritative over a stored value (12-factor: env
	// overrides stored config, matching gh's GH_TOKEN precedence).
	if err := store.Set(ctx, "GITHUB_TOKEN", []byte("stored")); err != nil {
		t.Fatalf("Set: %v", err)
	}
	got, err = store.Get(ctx, "GITHUB_TOKEN")
	if err != nil {
		t.Fatalf("Get with env set: %v", err)
	}
	if string(got.Value) != "from-env" {
		t.Fatalf("precedence: got %q, want env value %q", got.Value, "from-env")
	}
}

func TestOpenSecretsCustomDir(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)
	unsetEnv(t, "OPENAI_API_KEY")

	dir := filepath.Join(tmp, "custom-secrets")
	cfg := Default()
	cfg.Secrets.Dir = dir

	store, err := OpenSecrets(cfg)
	if err != nil {
		t.Fatalf("OpenSecrets: %v", err)
	}

	ctx := context.Background()
	if err := store.Set(ctx, "OPENAI_API_KEY", []byte("sk-x")); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "OPENAI_API_KEY")); err != nil {
		t.Fatalf("secret not written to custom dir: %v", err)
	}
}

func TestOpenSecretsExplicitFileBackend(t *testing.T) {
	dir := t.TempDir()
	cfg := Default()
	cfg.Secrets.Backend = "file"
	cfg.Secrets.Dir = dir

	store, err := OpenSecrets(cfg)
	if err != nil {
		t.Fatalf("OpenSecrets: %v", err)
	}

	ctx := context.Background()
	if err := store.Set(ctx, "GITHUB_TOKEN", []byte("v")); err != nil {
		t.Fatalf("Set: %v", err)
	}
	got, err := store.Get(ctx, "GITHUB_TOKEN")
	if err != nil || string(got.Value) != "v" {
		t.Fatalf("file backend round-trip: %v %v", got, err)
	}
}

func TestOpenSecretsUnknownBackend(t *testing.T) {
	cfg := Default()
	cfg.Secrets.Backend = "definitely-not-a-backend"
	if _, err := OpenSecrets(cfg); err == nil {
		t.Fatal("expected error for unknown backend")
	}
}
