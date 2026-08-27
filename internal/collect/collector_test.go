package collect_test

import (
	"context"
	"errors"
	"testing"

	"hop.top/kit/go/integrations/repohost"
	ghmock "hop.top/kit/go/integrations/repohost/github/mock"
	glmock "hop.top/kit/go/integrations/repohost/gitlab/mock"

	"hop.top/rsx/internal/collect"
	"hop.top/rsx/internal/model"
	"hop.top/rsx/internal/util"
)

func baselineTarget(provider, host string) util.RepoTarget {
	return util.RepoTarget{
		Provider: provider,
		Host:     host,
		Owner:    "kit-test",
		Name:     "fixture",
		URL:      "https://" + host + "/kit-test/fixture",
	}
}

func openMock(t *testing.T, provider string) repohost.Host {
	t.Helper()
	host, err := repohost.Open(context.Background(), repohost.Config{Provider: provider})
	if err != nil {
		t.Fatalf("Open(%s): %v", provider, err)
	}
	return host
}

// TestCollectPortableSignalsPerDriver proves the Host-backed signal
// set behaves identically across drivers: same collector, different
// registered mock providers.
func TestCollectPortableSignalsPerDriver(t *testing.T) {
	cases := []struct {
		provider string
		reset    func()
		host     string
	}{
		{provider: "github-mock", reset: ghmock.Reset, host: "github.com"},
		{provider: "gitlab-mock", reset: glmock.Reset, host: "gitlab.com"},
	}
	for _, tc := range cases {
		t.Run(tc.provider, func(t *testing.T) {
			t.Cleanup(tc.reset)
			c := collect.New(openMock(t, tc.provider), nil)

			result, err := c.Collect(context.Background(), baselineTarget(tc.provider, tc.host))
			if err != nil {
				t.Fatalf("Collect: %v", err)
			}

			if result.Repo.Owner != "kit-test" || result.Repo.Name != "fixture" {
				t.Fatalf("unexpected repo identity: %s/%s", result.Repo.Owner, result.Repo.Name)
			}
			if result.Repo.URL != "https://example.test/kit-test/fixture" {
				t.Fatalf("expected host-provided HTML URL, got %s", result.Repo.URL)
			}
			if result.Activity.OpenPRs != 1 {
				t.Fatalf("expected 1 open PR from baseline, got %d", result.Activity.OpenPRs)
			}
			if result.Activity.OpenIssues != 1 {
				t.Fatalf("expected 1 open issue from baseline, got %d", result.Activity.OpenIssues)
			}
			if result.Maintenance.BranchProtection != "unknown" {
				t.Fatalf("expected unknown branch protection, got %q", result.Maintenance.BranchProtection)
			}
			// Signals outside the unified SPI must degrade to zero
			// values without an enricher — never fabricated.
			if result.Activity.Stars != 0 || result.Community.Contributors != 0 {
				t.Fatalf("expected zero-valued enrichment signals, got stars=%d contributors=%d",
					result.Activity.Stars, result.Community.Contributors)
			}
			if !result.License.Unknown {
				t.Fatal("expected unknown license without enrichment")
			}
			if len(result.Security.Checks) != 1 || result.Security.Checks[0].Name != "repository_visibility" {
				t.Fatalf("expected only the portable visibility check, got %+v", result.Security.Checks)
			}
		})
	}
}

type stubEnricher struct {
	target util.RepoTarget
	called bool
	err    error
}

func (e *stubEnricher) Enrich(_ context.Context, target util.RepoTarget, result *model.AnalysisResult) error {
	e.called = true
	e.target = target
	if e.err != nil {
		return e.err
	}
	result.Activity.Stars = 42
	return nil
}

func TestCollectAppliesEnricher(t *testing.T) {
	t.Cleanup(ghmock.Reset)
	enricher := &stubEnricher{}
	c := collect.New(openMock(t, "github-mock"), enricher)

	result, err := c.Collect(context.Background(), baselineTarget("github", "github.com"))
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if !enricher.called {
		t.Fatal("expected enricher to run")
	}
	if enricher.target.Owner != "kit-test" {
		t.Fatalf("enricher saw wrong target: %+v", enricher.target)
	}
	if result.Activity.Stars != 42 {
		t.Fatalf("expected enriched stars, got %d", result.Activity.Stars)
	}
}

func TestCollectAbortsOnEnricherError(t *testing.T) {
	t.Cleanup(ghmock.Reset)
	boom := errors.New("boom")
	c := collect.New(openMock(t, "github-mock"), &stubEnricher{err: boom})

	_, err := c.Collect(context.Background(), baselineTarget("github", "github.com"))
	if !errors.Is(err, boom) {
		t.Fatalf("expected enricher error to propagate, got %v", err)
	}
}

func TestCollectAbortsOnRepoError(t *testing.T) {
	t.Cleanup(ghmock.Reset)
	ghmock.SetError("GetRepo", repohost.ErrRepoNotFound)
	c := collect.New(openMock(t, "github-mock"), nil)

	_, err := c.Collect(context.Background(), baselineTarget("github", "github.com"))
	if !errors.Is(err, repohost.ErrRepoNotFound) {
		t.Fatalf("expected repo-not-found to abort collection, got %v", err)
	}
}

func TestCollectAbortsOnListAuthError(t *testing.T) {
	t.Cleanup(glmock.Reset)
	glmock.SetError("ListPullRequests", &collect.AuthError{
		Provider:   "gitlab",
		StatusCode: 401,
		URL:        "https://gitlab.example/api",
	})
	c := collect.New(openMock(t, "gitlab-mock"), nil)

	_, err := c.Collect(context.Background(), baselineTarget("gitlab", "gitlab.com"))
	var authErr *collect.AuthError
	if !errors.As(err, &authErr) {
		t.Fatalf("expected auth error to abort collection, got %T: %v", err, err)
	}
	if authErr.Provider != "gitlab" {
		t.Fatalf("expected gitlab provider on auth error, got %q", authErr.Provider)
	}
}

func TestCollectToleratesTransientListErrors(t *testing.T) {
	t.Cleanup(ghmock.Reset)
	ghmock.SetError("ListPullRequests", errors.New("flaky network"))
	c := collect.New(openMock(t, "github-mock"), nil)

	result, err := c.Collect(context.Background(), baselineTarget("github", "github.com"))
	if err != nil {
		t.Fatalf("transient list failure must stay best-effort, got %v", err)
	}
	if result.Activity.OpenPRs != 0 {
		t.Fatalf("expected zero PR signals after transient failure, got %d", result.Activity.OpenPRs)
	}
	if result.Activity.OpenIssues != 1 {
		t.Fatalf("expected issue signals to survive PR failure, got %d", result.Activity.OpenIssues)
	}
}
