package cli

import (
	"context"
	"errors"
	"os"
	"testing"

	"hop.top/kit/go/storage/secret"
	"hop.top/rsx/internal/config"
)

// failingStore rejects every write, standing in for a read-only
// backend (the old env-only default).
type failingStore struct{}

func (failingStore) Get(context.Context, string) (*secret.Secret, error) {
	return nil, secret.ErrNotFound
}
func (failingStore) List(context.Context, string) ([]string, error) { return nil, nil }
func (failingStore) Exists(context.Context, string) (bool, error)   { return false, nil }
func (failingStore) Set(context.Context, string, []byte) error      { return secret.ErrNotSupported }
func (failingStore) Delete(context.Context, string) error           { return secret.ErrNotSupported }

// unsetEnv removes name for the test, restoring afterwards. Empty-but-
// set is not enough: it would still shadow stored values via the env
// read-through.
func unsetEnv(t *testing.T, name string) {
	t.Helper()
	t.Setenv(name, "sentinel")
	if err := os.Unsetenv(name); err != nil {
		t.Fatal(err)
	}
}

func newSecretsTestApp(t *testing.T) *App {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	unsetEnv(t, "GITHUB_TOKEN")
	unsetEnv(t, "OPENAI_API_KEY")

	cfg := config.Default()
	store, err := config.OpenSecrets(cfg)
	if err != nil {
		t.Fatalf("OpenSecrets: %v", err)
	}
	return &App{Config: cfg, Secrets: store}
}

func TestConfigSetGithubTokenRoundTrips(t *testing.T) {
	app := newSecretsTestApp(t)

	if _, err := runConfigCmd(t, app, "set", "github_token", "tok123"); err != nil {
		t.Fatalf("config set github_token: %v", err)
	}

	got, err := app.Secrets.Get(context.Background(), "GITHUB_TOKEN")
	if err != nil {
		t.Fatalf("Get after config set: %v", err)
	}
	if string(got.Value) != "tok123" {
		t.Fatalf("stored token = %q, want %q", got.Value, "tok123")
	}
}

func TestConfigSetOpenAIKeyRoundTrips(t *testing.T) {
	app := newSecretsTestApp(t)

	if _, err := runConfigCmd(t, app, "set", "openai_key", "sk-abc"); err != nil {
		t.Fatalf("config set openai_key: %v", err)
	}

	got, err := app.Secrets.Get(context.Background(), "OPENAI_API_KEY")
	if err != nil {
		t.Fatalf("Get after config set: %v", err)
	}
	if string(got.Value) != "sk-abc" {
		t.Fatalf("stored key = %q, want %q", got.Value, "sk-abc")
	}
}

func TestPersistInitSecretsStores(t *testing.T) {
	app := newSecretsTestApp(t)
	ctx := context.Background()

	if err := persistInitSecrets(ctx, app.Secrets, "gh-tok", "oa-key"); err != nil {
		t.Fatalf("persistInitSecrets: %v", err)
	}

	for key, want := range map[string]string{
		"GITHUB_TOKEN":   "gh-tok",
		"OPENAI_API_KEY": "oa-key",
	} {
		got, err := app.Secrets.Get(ctx, key)
		if err != nil {
			t.Fatalf("Get %s: %v", key, err)
		}
		if string(got.Value) != want {
			t.Fatalf("%s = %q, want %q", key, got.Value, want)
		}
	}
}

func TestPersistInitSecretsSurfacesWriteFailure(t *testing.T) {
	err := persistInitSecrets(context.Background(), failingStore{}, "gh-tok", "")
	if err == nil {
		t.Fatal("write failed but persistInitSecrets returned nil — token silently dropped")
	}

	var coded CodedError
	if !errors.As(err, &coded) {
		t.Fatalf("error %v is not a CodedError", err)
	}
	if coded.ExitCode == 0 {
		t.Fatal("coded error carries exit code 0 — would exit success on a dropped token")
	}
}
