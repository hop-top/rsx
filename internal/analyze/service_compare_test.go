package analyze

import (
	"context"
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"hop.top/kit/go/integrations/repohost"
	glmock "hop.top/kit/go/integrations/repohost/gitlab/mock"

	"hop.top/rsx/internal/config"
	gh "hop.top/rsx/internal/github"
	"hop.top/rsx/internal/util"
)

var repoObjectPath = regexp.MustCompile(`^/repos/[^/]+/[^/]+$`)

// stubGitHubClient serves minimal valid payloads for any GitHub repo:
// an empty object for the repo resource, an empty array everywhere
// else (PRs, issues, contributors, releases, contents).
func stubGitHubClient() *gh.Client {
	return gh.NewWithHTTPClient("token", &http.Client{
		Transport: stubTransport(func(r *http.Request) (*http.Response, error) {
			body := `[]`
			if repoObjectPath.MatchString(r.URL.Path) {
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
}

func TestCompareAcrossHostsSetsCrossHostCaveat(t *testing.T) {
	t.Cleanup(glmock.Reset)
	glmock.SetRepo("kit-test/fixture", repohost.Repo{
		Owner:   "kit-test",
		Name:    "fixture",
		HTMLURL: "https://gitlab.com/kit-test/fixture",
	})
	svc := &Service{cfg: config.Default(), gh: stubGitHubClient()}
	svc.openHost = func(ctx context.Context, target util.RepoTarget) (repohost.Host, error) {
		return repohost.Open(ctx, repohost.Config{Provider: "gitlab-mock"})
	}

	out, err := svc.Compare(context.Background(),
		[]string{"foo/bar", "gitlab.com/kit-test/fixture"}, "quick", "balanced", false)
	if err != nil {
		t.Fatalf("Compare failed: %v", err)
	}
	if !out.CrossHost {
		t.Fatal("expected CrossHost caveat for a github+gitlab comparison")
	}
}

func TestCompareSameHostHasNoCrossHostCaveat(t *testing.T) {
	svc := &Service{cfg: config.Default(), gh: stubGitHubClient()}

	out, err := svc.Compare(context.Background(),
		[]string{"foo/bar", "foo/baz"}, "quick", "balanced", false)
	if err != nil {
		t.Fatalf("Compare failed: %v", err)
	}
	if out.CrossHost {
		t.Fatal("expected no CrossHost caveat for a same-host comparison")
	}
}
