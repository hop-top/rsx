package analyze

import (
	"context"
	"errors"
	"testing"

	"hop.top/kit/go/integrations/repohost"
	glmock "hop.top/kit/go/integrations/repohost/gitlab/mock"

	"hop.top/rsx/internal/collect"
	"hop.top/rsx/internal/config"
	"hop.top/rsx/internal/util"
)

func mockGitLabService(t *testing.T) *Service {
	t.Helper()
	t.Cleanup(glmock.Reset)
	svc := &Service{cfg: config.Default()}
	svc.openHost = func(ctx context.Context, target util.RepoTarget) (repohost.Host, error) {
		if target.Provider != "gitlab" {
			t.Fatalf("expected gitlab provider, got %q", target.Provider)
		}
		return repohost.Open(ctx, repohost.Config{Provider: "gitlab-mock"})
	}
	return svc
}

func TestAnalyzeRoutesGitLabThroughHostDriver(t *testing.T) {
	svc := mockGitLabService(t)

	result, err := svc.Analyze(context.Background(), "gitlab.com/kit-test/fixture", "quick", "balanced", false)
	if err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}
	if result.Repo.Owner != "kit-test" || result.Repo.Name != "fixture" {
		t.Fatalf("unexpected repo identity: %s/%s", result.Repo.Owner, result.Repo.Name)
	}
	if result.Activity.OpenPRs != 1 || result.Activity.OpenIssues != 1 {
		t.Fatalf("expected baseline PR/issue signals, got PRs=%d issues=%d",
			result.Activity.OpenPRs, result.Activity.OpenIssues)
	}
	// GitHub-only enrichment signals degrade to zero values on other
	// hosts — never fabricated.
	if result.Activity.Stars != 0 || result.Community.Contributors != 0 {
		t.Fatalf("expected degraded enrichment signals, got stars=%d contributors=%d",
			result.Activity.Stars, result.Community.Contributors)
	}
	if !result.License.Unknown {
		t.Fatal("expected unknown license for unenriched host")
	}
}

// TestAnalyzeTemplateSummaryNotLabeledAI pins the labeling honesty:
// recommendation and FAQs come from deterministic templates and the
// LLM client is never invoked, so the summary must not claim
// ai_enabled even when the AI config flag is on.
func TestAnalyzeTemplateSummaryNotLabeledAI(t *testing.T) {
	svc := mockGitLabService(t)
	svc.cfg.AI.Enabled = true
	svc.cfg.AI.FAQ = true

	result, err := svc.Analyze(context.Background(), "gitlab.com/kit-test/fixture", "quick", "balanced", false)
	if err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}
	if result.Summary.AIEnabled {
		t.Fatal("template-generated summary must not be labeled AI-generated")
	}
	if result.Summary.Recommendation == "" {
		t.Fatal("expected deterministic recommendation with AI config enabled")
	}
	if len(result.Summary.FAQs) == 0 {
		t.Fatal("expected template FAQs with AI config enabled")
	}
}

func TestAnalyzeGitLabAuthErrorAborts(t *testing.T) {
	svc := mockGitLabService(t)
	glmock.SetError("ListIssues", &collect.AuthError{Provider: "gitlab", StatusCode: 401, URL: "https://gitlab.com/api"})

	_, err := svc.Analyze(context.Background(), "gitlab.com/kit-test/fixture", "quick", "balanced", false)

	var authErr *collect.AuthError
	if !errors.As(err, &authErr) {
		t.Fatalf("expected auth error to abort analyze, got %T: %v", err, err)
	}
	if authErr.Provider != "gitlab" {
		t.Fatalf("expected gitlab auth error, got %+v", authErr)
	}
}
