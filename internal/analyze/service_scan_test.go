package analyze

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hop.top/rsx/internal/config"
	gh "hop.top/rsx/internal/github"
)

func TestScanAnalyzesGoDependencies(t *testing.T) {
	dir := t.TempDir()
	gomod := "module example.com/app\n\nrequire github.com/foo/bar v1.0.0\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}

	client := gh.NewWithHTTPClient("token", &http.Client{
		Transport: stubTransport(func(r *http.Request) (*http.Response, error) {
			body := `[]`
			if strings.HasSuffix(r.URL.Path, "/repos/foo/bar") {
				body = `{}`
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Status:     http.StatusText(http.StatusOK),
				Header:     http.Header{},
				Body:       io.NopCloser(strings.NewReader(body)),
			}, nil
		}),
	})
	svc := &Service{cfg: config.Default(), gh: client}

	result, err := svc.Scan(context.Background(), dir, "quick", "balanced", false)
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}
	if len(result.Analyses) != 1 {
		t.Fatalf("expected the go.mod dependency to be analyzed, got %d analyses (unresolved: %d)",
			len(result.Analyses), len(result.Unresolved))
	}
	if got := result.Analyses[0].Repo.Owner + "/" + result.Analyses[0].Repo.Name; got != "foo/bar" {
		t.Fatalf("expected analysis of foo/bar, got %s", got)
	}
	if len(result.Unresolved) != 0 {
		t.Fatalf("expected no unresolved deps, got %d", len(result.Unresolved))
	}
}
