package policy

import (
	"strings"
	"testing"

	"hop.top/rsx/internal/model"
)

func scoresFixture(categories map[string]model.CategoryScore) model.AnalysisResult {
	return model.AnalysisResult{
		Scores: model.ScoreBreakdown{Categories: categories},
	}
}

// A minimum-score gate must measure what the repository actually
// scored, not the profile-boosted value: raw security 3.5 under
// strict-security's x2 multiplier is still far below the minimum of 7.
func TestThresholdsEvaluateRawScores(t *testing.T) {
	result := scoresFixture(map[string]model.CategoryScore{
		"security": {ID: "security", Score: 3.5, Weight: 0.22, Multiplier: 1},
	})

	policyResult := Apply(&result, BuiltIn("strict-security"))

	if policyResult.Passed {
		t.Fatal("expected raw security 3.5 to fail minimum 7 despite x2 multiplier")
	}
	found := false
	for _, threshold := range policyResult.Thresholds {
		if strings.Contains(threshold, "security below minimum") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected security threshold failure, got %v", policyResult.Thresholds)
	}
	if got := result.Scores.Categories["security"].Score; got != 3.5 {
		t.Fatalf("category score must stay raw after Apply, got %.1f", got)
	}
}

// Multipliers must reweight aggregation: Overall is recomputed from
// the multiplied, clamped category values, so a security-heavy
// profile actually moves the overall score.
func TestMultipliersRecomputeOverall(t *testing.T) {
	result := scoresFixture(map[string]model.CategoryScore{
		"security": {ID: "security", Score: 8, Weight: 0.5, Multiplier: 1},
		"license":  {ID: "license", Score: 8, Weight: 0.5, Multiplier: 1},
	})
	result.Scores.Overall = 8.0

	policyResult := Apply(&result, BuiltIn("strict-security"))

	if !policyResult.Passed {
		t.Fatalf("expected pass, got vetoes %v thresholds %v", policyResult.Vetoes, policyResult.Thresholds)
	}
	// security 8 x2 clamps to 10; license stays 8: 10*0.5 + 8*0.5 = 9.0.
	if result.Scores.Overall != 9.0 {
		t.Fatalf("expected Overall recomputed to 9.0, got %.1f", result.Scores.Overall)
	}
	if !strings.Contains(result.Summary.Deterministic, "9.0") {
		t.Fatalf("expected summary to carry recomputed overall, got %q", result.Summary.Deterministic)
	}
	if got := result.Scores.Categories["security"].Score; got != 8 {
		t.Fatalf("rendered security score must stay raw 8, got %.1f", got)
	}
	if got := result.Scores.Categories["security"].Multiplier; got != 2 {
		t.Fatalf("expected security multiplier 2 recorded, got %.1f", got)
	}
}

// Multiplied category values are clamped to the 0..10 scale before
// aggregation: a x2 on a raw 8 contributes 10, never 16.
func TestMultipliedCategoryValuesClampAtTen(t *testing.T) {
	result := scoresFixture(map[string]model.CategoryScore{
		"security": {ID: "security", Score: 8, Weight: 1, Multiplier: 1},
	})

	Apply(&result, BuiltIn("strict-security"))

	if result.Scores.Overall != 10.0 {
		t.Fatalf("expected clamped Overall 10.0, got %.1f", result.Scores.Overall)
	}
}
