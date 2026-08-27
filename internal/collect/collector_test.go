package collect_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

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
			if result.Security.Checks[0].Status != "ok" || result.Security.Checks[0].Score != 10 {
				t.Fatalf("public active repo must score full visibility, got %+v", result.Security.Checks[0])
			}
		})
	}
}

// TestCollectDoesNotFabricateSignals pins the removal of the
// constants and name-guesses that used to ship as measured JSON:
// time-to-first-response (was hardcoded 24), issue response rate (was
// hardcoded 0.75), and registry packages (was a repo-name substring
// guess). None of them may reappear in the serialized output.
func TestCollectDoesNotFabricateSignals(t *testing.T) {
	t.Cleanup(ghmock.Reset)
	c := collect.New(openMock(t, "github-mock"), nil)

	result, err := c.Collect(context.Background(), baselineTarget("github", "github.com"))
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}

	activityJSON, err := json.Marshal(result.Activity)
	if err != nil {
		t.Fatalf("marshal activity: %v", err)
	}
	for _, key := range []string{"time_to_first_response_hours", "issue_response_rate_30d"} {
		if bytes.Contains(activityJSON, []byte(key)) {
			t.Fatalf("fabricated signal %q resurfaced in activity JSON: %s", key, activityJSON)
		}
	}

	adoptionJSON, err := json.Marshal(result.Adoption)
	if err != nil {
		t.Fatalf("marshal adoption: %v", err)
	}
	if bytes.Contains(adoptionJSON, []byte("registry_packages")) {
		t.Fatalf("name-guessed registry_packages resurfaced in adoption JSON: %s", adoptionJSON)
	}

	for _, ev := range result.Evidence {
		switch ev.Key {
		case "time_to_first_response_hours", "issue_response_rate_30d", "registry_packages":
			t.Fatalf("evidence claims removed signal %q", ev.Key)
		}
	}
}

// TestCollectEvidenceProvenance proves every portable signal ships an
// evidence row with source, sample window, observation time, and a
// proxy flag on derived stand-ins.
func TestCollectEvidenceProvenance(t *testing.T) {
	t.Cleanup(ghmock.Reset)
	now := time.Now()
	ghmock.SetPullRequests([]repohost.PullRequest{
		{State: "merged", CreatedAt: now.Add(-30 * time.Hour), UpdatedAt: now.Add(-2 * time.Hour)},
		{State: "open", CreatedAt: now.Add(-time.Hour)},
	})
	c := collect.New(openMock(t, "github-mock"), nil)

	result, err := c.Collect(context.Background(), baselineTarget("github", "github.com"))
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if len(result.Evidence) == 0 {
		t.Fatal("expected evidence rows for portable signals")
	}

	byKey := map[string]model.Evidence{}
	for _, ev := range result.Evidence {
		if ev.ObservedAt == nil || ev.ObservedAt.IsZero() {
			t.Fatalf("evidence %q missing ObservedAt", ev.Key)
		}
		if ev.Source == "" {
			t.Fatalf("evidence %q missing source", ev.Key)
		}
		if ev.Value == "unavailable" {
			if ev.Confidence != 0 {
				t.Fatalf("evidence %q is unavailable but claims confidence %v", ev.Key, ev.Confidence)
			}
		} else if ev.Confidence <= 0 || ev.Confidence > 1 {
			t.Fatalf("evidence %q has out-of-range confidence %v", ev.Key, ev.Confidence)
		}
		byKey[ev.Key] = ev
	}

	openPRs, ok := byKey["open_prs"]
	if !ok {
		t.Fatal("expected open_prs evidence")
	}
	if openPRs.SampleWindow == "" {
		t.Fatal("open_prs evidence missing sample window")
	}
	if openPRs.Proxy {
		t.Fatal("open_prs is measured, must not be proxy-marked")
	}

	cadence, ok := byKey["commit_cadence_30d"]
	if !ok {
		t.Fatal("expected commit_cadence_30d evidence")
	}
	if !cadence.Proxy {
		t.Fatal("commit cadence is a merged-PR-velocity stand-in and must be proxy-marked")
	}
	if cadence.Method == "" {
		t.Fatal("proxy evidence must spell out its derivation in Method")
	}
	if cadence.Confidence >= 0.8 {
		t.Fatalf("proxy evidence must carry lowered confidence, got %v", cadence.Confidence)
	}

	maintainer, ok := byKey["latest_maintainer_activity_at"]
	if !ok {
		t.Fatal("expected latest_maintainer_activity_at evidence")
	}
	if !maintainer.Proxy || maintainer.Confidence >= 0.8 {
		t.Fatalf("maintainer-activity stand-in must be proxy-marked at lowered confidence, got %+v", maintainer)
	}
}

// TestCollectOmitsDeadFields pins the cull of fields no collector
// ever wrote: the constant branch_protection "unknown", the
// never-measured contributor concentration, and the always-zero (yet
// scored) package downloads must stay out of the serialized result.
func TestCollectOmitsDeadFields(t *testing.T) {
	t.Cleanup(ghmock.Reset)
	c := collect.New(openMock(t, "github-mock"), nil)

	result, err := c.Collect(context.Background(), baselineTarget("github", "github.com"))
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}

	resultJSON, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	for _, key := range []string{"branch_protection", "contributor_concentration", "package_downloads_30d"} {
		if bytes.Contains(resultJSON, []byte(key)) {
			t.Fatalf("dead field %q resurfaced in result JSON", key)
		}
	}
}

// TestRepositoryVisibilityReflectsFetchedState pins the visibility
// check to the observed private/archived flags instead of the old
// hardcoded 10/ok constant.
func TestRepositoryVisibilityReflectsFetchedState(t *testing.T) {
	cases := []struct {
		name       string
		repo       repohost.Repo
		wantStatus string
		wantFull   bool
	}{
		{
			name:       "archived",
			repo:       repohost.Repo{Owner: "kit-test", Name: "fixture", Raw: map[string]any{"archived": true}},
			wantStatus: "archived",
		},
		{
			name:       "private",
			repo:       repohost.Repo{Owner: "kit-test", Name: "fixture", Private: true, Raw: map[string]any{}},
			wantStatus: "private",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(ghmock.Reset)
			ghmock.SetRepo("kit-test/fixture", tc.repo)
			c := collect.New(openMock(t, "github-mock"), nil)

			result, err := c.Collect(context.Background(), baselineTarget("github", "github.com"))
			if err != nil {
				t.Fatalf("Collect: %v", err)
			}
			if len(result.Security.Checks) != 1 {
				t.Fatalf("expected one visibility check, got %+v", result.Security.Checks)
			}
			check := result.Security.Checks[0]
			if check.Status != tc.wantStatus {
				t.Fatalf("expected status %q, got %+v", tc.wantStatus, check)
			}
			if check.Score >= 10 {
				t.Fatalf("%s repo must not score full visibility, got %+v", tc.name, check)
			}
			if len(check.Details) == 0 {
				t.Fatalf("degraded visibility must explain itself, got %+v", check)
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
