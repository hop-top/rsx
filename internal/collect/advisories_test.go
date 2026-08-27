package collect_test

import (
	"context"
	"testing"

	ghmock "hop.top/kit/go/integrations/repohost/github/mock"

	"hop.top/rsx/internal/collect"
	"hop.top/rsx/internal/model"
	"hop.top/rsx/internal/util"
)

func advisoryRecords(result model.AnalysisResult) []model.Evidence {
	var out []model.Evidence
	for _, evidence := range result.Evidence {
		if evidence.Key == collect.AdvisoryEvidenceKey {
			out = append(out, evidence)
		}
	}
	return out
}

// Hosts without advisory collection must say so: zero vulnerability
// counts with no advisory evidence would read as a clean measurement.
func TestCollectMarksAdvisoriesUnavailableWithoutEnricher(t *testing.T) {
	t.Cleanup(ghmock.Reset)
	c := collect.New(openMock(t, "github-mock"), nil)

	result, err := c.Collect(context.Background(), baselineTarget("github", "github.com"))
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}

	records := advisoryRecords(result)
	if len(records) != 1 {
		t.Fatalf("expected exactly one advisory evidence record, got %d", len(records))
	}
	if records[0].Value != "unavailable" {
		t.Fatalf("expected unavailable advisory evidence, got %q", records[0].Value)
	}
	if records[0].Confidence != 0 {
		t.Fatalf("expected zero confidence, got %.2f", records[0].Confidence)
	}
}

type advisoryEnricher struct{}

func (advisoryEnricher) Enrich(_ context.Context, _ util.RepoTarget, result *model.AnalysisResult) error {
	result.Evidence = append(result.Evidence, model.Evidence{
		Type:       "github",
		Key:        collect.AdvisoryEvidenceKey,
		Value:      "checked: 0 critical, 0 high",
		Source:     "github/security-advisories",
		Confidence: 0.9,
	})
	return nil
}

// An enricher that measured advisories owns the record; the fallback
// must not stack a second, contradictory one.
func TestCollectKeepsEnricherAdvisoryEvidence(t *testing.T) {
	t.Cleanup(ghmock.Reset)
	c := collect.New(openMock(t, "github-mock"), advisoryEnricher{})

	result, err := c.Collect(context.Background(), baselineTarget("github", "github.com"))
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}

	records := advisoryRecords(result)
	if len(records) != 1 {
		t.Fatalf("expected exactly one advisory evidence record, got %d", len(records))
	}
	if records[0].Value != "checked: 0 critical, 0 high" {
		t.Fatalf("expected the enricher's measured record to stand, got %q", records[0].Value)
	}
}
