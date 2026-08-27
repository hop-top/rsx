package analyze

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hop.top/rsx/internal/config"
	gh "hop.top/rsx/internal/github"
)

type stubTransport func(*http.Request) (*http.Response, error)

func (f stubTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestScanAbortsOnAuthError(t *testing.T) {
	dir := t.TempDir()
	pkg := `{"dependencies": {"@foo/bar": "1.0.0"}}`
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(pkg), 0o644); err != nil {
		t.Fatal(err)
	}

	client := gh.NewWithHTTPClient("stale-token", &http.Client{
		Transport: stubTransport(func(*http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusUnauthorized,
				Status:     http.StatusText(http.StatusUnauthorized),
				Header:     http.Header{},
				Body:       io.NopCloser(strings.NewReader(`{"message":"Bad credentials"}`)),
			}, nil
		}),
	})
	svc := &Service{cfg: config.Default(), gh: client}

	_, err := svc.Scan(context.Background(), dir, "quick", "balanced", false)

	var authErr *gh.AuthError
	if !errors.As(err, &authErr) {
		t.Fatalf("expected scan to abort with auth error, got %T: %v", err, err)
	}
}
