package policy

import (
	"testing"

	"hop.top/rsx/internal/model"
)

func TestCommercialPolicyVetoesUnknownLicense(t *testing.T) {
	result := model.AnalysisResult{
		Repo: model.RepoRef{Archived: false},
		License: model.LicenseSignals{
			Unknown:              true,
			CommercialCompatible: false,
		},
		Security: model.SecuritySignals{},
		Scores: model.ScoreBreakdown{
			Categories: map[string]model.CategoryScore{
				"license":  {ID: "license", Score: 8},
				"security": {ID: "security", Score: 8},
			},
		},
	}

	policyResult := Apply(&result, BuiltIn("commercial"))
	if policyResult.Passed {
		t.Fatal("expected commercial policy to fail unknown license")
	}
	if len(policyResult.Vetoes) == 0 {
		t.Fatal("expected vetoes")
	}
	if result.Scores.Categories["license"].Multiplier <= 1 {
		t.Fatal("expected license multiplier to be applied")
	}
}
