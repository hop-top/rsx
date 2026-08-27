package github

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"hop.top/rsx/internal/collect"
	"hop.top/rsx/internal/model"
)

const advisoriesBody = `[
	{"ghsa_id":"GHSA-1111","severity":"critical","state":"published"},
	{"ghsa_id":"GHSA-2222","severity":"critical","state":"published"},
	{"ghsa_id":"GHSA-3333","severity":"high","state":"published"},
	{"ghsa_id":"GHSA-4444","severity":"medium","state":"published"},
	{"ghsa_id":"GHSA-5555","severity":"critical","state":"withdrawn","withdrawn_at":"2024-01-01T00:00:00Z"}
]`

func advisoryEvidence(t *testing.T, result *model.AnalysisResult) model.Evidence {
	t.Helper()
	for _, evidence := range result.Evidence {
		if evidence.Key == collect.AdvisoryEvidenceKey {
			return evidence
		}
	}
	t.Fatalf("expected %s evidence record, got %+v", collect.AdvisoryEvidenceKey, result.Evidence)
	return model.Evidence{}
}

func TestEnrichAdvisoriesCountsPublishedSeverities(t *testing.T) {
	c := newStubClient("", func(r *http.Request) (*http.Response, error) {
		if !strings.HasSuffix(r.URL.Path, "/security-advisories") {
			t.Fatalf("unexpected request %s", r.URL)
		}
		return stubResponse(http.StatusOK, advisoriesBody, nil), nil
	})

	var result model.AnalysisResult
	if err := c.enrichAdvisories(context.Background(), "o", "r", &result); err != nil {
		t.Fatalf("enrichAdvisories: %v", err)
	}

	if result.Security.CriticalVulnerabilities != 2 {
		t.Fatalf("expected 2 critical (withdrawn excluded), got %d", result.Security.CriticalVulnerabilities)
	}
	if result.Security.HighVulnerabilities != 1 {
		t.Fatalf("expected 1 high, got %d", result.Security.HighVulnerabilities)
	}
	evidence := advisoryEvidence(t, &result)
	if !strings.Contains(evidence.Value, "checked") {
		t.Fatalf("expected measured evidence, got %q", evidence.Value)
	}
	if evidence.Confidence < 0.9 {
		t.Fatalf("expected high confidence on measured advisories, got %.2f", evidence.Confidence)
	}
}

// A failed fetch must never masquerade as a clean bill of health: the
// counts stay zero but the evidence says unavailable, not measured.
func TestEnrichAdvisoriesUnavailableOnFetchFailure(t *testing.T) {
	c := newStubClient("", func(*http.Request) (*http.Response, error) {
		return stubResponse(http.StatusNotFound, `{"message":"Not Found"}`, nil), nil
	})

	var result model.AnalysisResult
	if err := c.enrichAdvisories(context.Background(), "o", "r", &result); err != nil {
		t.Fatalf("non-auth fetch failure must stay best-effort, got %v", err)
	}

	if result.Security.CriticalVulnerabilities != 0 || result.Security.HighVulnerabilities != 0 {
		t.Fatal("expected zero counts on fetch failure")
	}
	evidence := advisoryEvidence(t, &result)
	if evidence.Value != "unavailable" {
		t.Fatalf("expected unavailable evidence, got %q", evidence.Value)
	}
	if evidence.Confidence != 0 {
		t.Fatalf("unavailable advisories must carry zero confidence, got %.2f", evidence.Confidence)
	}
}

func TestEnrichAdvisoriesPropagatesAuthError(t *testing.T) {
	c := newStubClient("stale-token", func(*http.Request) (*http.Response, error) {
		return stubResponse(http.StatusUnauthorized, `{"message":"Bad credentials"}`, nil), nil
	})

	var result model.AnalysisResult
	err := c.enrichAdvisories(context.Background(), "o", "r", &result)

	var authErr *AuthError
	if !errors.As(err, &authErr) {
		t.Fatalf("expected auth error to propagate, got %T: %v", err, err)
	}
}
