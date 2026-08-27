package cli

import (
	"strings"
	"testing"
	"time"

	"hop.top/rsx/internal/model"
)

func explainFixture() model.AnalysisResult {
	observed := time.Date(2026, 8, 27, 0, 0, 0, 0, time.UTC)
	return model.AnalysisResult{
		Scores: model.ScoreBreakdown{
			Overall: 6.4,
			Categories: map[string]model.CategoryScore{
				"security": {
					ID: "security", Label: "Security", Score: 7, Weight: 0.22,
					Metrics: map[string]float64{"critical_vulns": 0},
				},
				"activity": {
					ID: "activity", Label: "Activity", Score: 5, Weight: 0.16,
					Metrics: map[string]float64{"stars": 1200, "open_prs": 4},
				},
			},
		},
		Evidence: []model.Evidence{
			{
				Type: "github", Key: "stars", Value: "1200",
				Source: "github/repos", ObservedAt: &observed, Confidence: 1,
			},
			{
				Type: "github", Key: "commit_cadence_30d", Value: "9",
				Source: "github/pulls", SampleWindow: "latest 50 PRs",
				Method: "merged-PR velocity stand-in; commits not sampled",
				Proxy:  true, ObservedAt: &observed, Confidence: 0.4,
			},
		},
	}
}

// TestExplainScoreDrivers pins the human explain surface: per-category
// weighted contributions with their metrics, largest first, so --json
// is not required to see why a score is what it is.
func TestExplainScoreDrivers(t *testing.T) {
	out := explainScoreDrivers(explainFixture())

	if !strings.Contains(out, "Score drivers") {
		t.Fatalf("missing score drivers header:\n%s", out)
	}
	securityIdx := strings.Index(out, "Security")
	activityIdx := strings.Index(out, "Activity")
	if securityIdx < 0 || activityIdx < 0 {
		t.Fatalf("expected both category labels:\n%s", out)
	}
	if securityIdx > activityIdx {
		t.Fatalf("categories must sort by weighted contribution (security 1.54 > activity 0.80):\n%s", out)
	}
	for _, want := range []string{"7.0 × 0.22 = 1.54", "stars=1200", "open_prs=4"} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q in score drivers:\n%s", want, out)
		}
	}
}

// TestExplainEvidence pins evidence surfacing in the human output:
// source, confidence, sample window, and proxy derivations.
func TestExplainEvidence(t *testing.T) {
	out := explainEvidence(explainFixture())

	if !strings.Contains(out, "Evidence") {
		t.Fatalf("missing evidence header:\n%s", out)
	}
	for _, want := range []string{
		"stars = 1200",
		"github/repos, conf 1.00",
		"latest 50 PRs",
		"proxy: merged-PR velocity stand-in; commits not sampled",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q in evidence output:\n%s", want, out)
		}
	}
}

func TestExplainSectionsEmptyWithoutData(t *testing.T) {
	var empty model.AnalysisResult
	if out := explainScoreDrivers(empty); out != "" {
		t.Fatalf("expected no score drivers section without categories, got:\n%s", out)
	}
	if out := explainEvidence(empty); out != "" {
		t.Fatalf("expected no evidence section without evidence, got:\n%s", out)
	}
}
