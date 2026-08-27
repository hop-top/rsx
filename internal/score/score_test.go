package score

import (
	"testing"

	"hop.top/rsx/internal/model"
)

// Build must produce raw category scores with neutral multipliers and
// an Overall equal to the weighted average of those raw scores.
func TestBuildOverallIsWeightedAverageOfRawScores(t *testing.T) {
	var result model.AnalysisResult
	Build(&result)

	var total float64
	for id, category := range result.Scores.Categories {
		if category.Multiplier != 1 {
			t.Fatalf("expected neutral multiplier on %s, got %.2f", id, category.Multiplier)
		}
		total += category.Score * category.Weight
	}
	if want := round1(total); result.Scores.Overall != want {
		t.Fatalf("expected Overall %.1f, got %.1f", want, result.Scores.Overall)
	}
}

// Aggregate weighs each category's multiplied, clamped value; a zero
// multiplier on hand-built fixtures counts as neutral.
func TestAggregateAppliesMultipliersWithClamp(t *testing.T) {
	result := model.AnalysisResult{
		Scores: model.ScoreBreakdown{
			Categories: map[string]model.CategoryScore{
				"security": {ID: "security", Score: 6, Weight: 0.5, Multiplier: 2},
				"license":  {ID: "license", Score: 8, Weight: 0.5},
			},
		},
	}

	Aggregate(&result)

	// security 6 x2 = 12 clamps to 10; license (neutral) stays 8.
	if want := 9.0; result.Scores.Overall != want {
		t.Fatalf("expected Overall %.1f, got %.1f", want, result.Scores.Overall)
	}
}
