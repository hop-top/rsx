package policy

import (
	"fmt"
	"strings"

	"hop.top/rsx/internal/model"
)

type Profile struct {
	Name                    string
	CategoryMultipliers     map[string]float64
	MinimumCategoryScores   map[string]float64
	RequireCommercialCompat bool
	FailOnArchived          bool
	FailOnUnknownLicense    bool
	FailOnCriticalVulns     bool
}

func BuiltIn(name string) Profile {
	switch name {
	case "commercial":
		return Profile{
			Name: "commercial",
			CategoryMultipliers: map[string]float64{
				"license":  1.75,
				"security": 1.25,
			},
			MinimumCategoryScores: map[string]float64{
				"license": 6,
			},
			RequireCommercialCompat: true,
			FailOnArchived:          true,
			FailOnUnknownLicense:    true,
		}
	case "strict-security":
		return Profile{
			Name: "strict-security",
			CategoryMultipliers: map[string]float64{
				"security": 2,
			},
			MinimumCategoryScores: map[string]float64{
				"security": 7,
			},
			FailOnArchived:      true,
			FailOnCriticalVulns: true,
		}
	default:
		return Profile{
			Name: "balanced",
			CategoryMultipliers: map[string]float64{
				"security": 1.1,
			},
			FailOnArchived: true,
		}
	}
}

func Apply(result *model.AnalysisResult, profile Profile) model.PolicyResult {
	policy := model.PolicyResult{
		Profile:  profile.Name,
		Passed:   true,
		ExitCode: 0,
	}

	for id, multiplier := range profile.CategoryMultipliers {
		if result.Scores.AppliedMultipliers == nil {
			result.Scores.AppliedMultipliers = map[string]float64{}
		}
		result.Scores.AppliedMultipliers[id] = multiplier
		if category, ok := result.Scores.Categories[id]; ok {
			category.Multiplier = multiplier
			category.Score = clamp(category.Score * multiplier)
			result.Scores.Categories[id] = category
		}
	}

	if profile.FailOnArchived && (result.Repo.Archived || result.Maintenance.Archived) {
		policy.Vetoes = append(policy.Vetoes, "repository is archived")
	}
	if profile.RequireCommercialCompat && !result.License.CommercialCompatible {
		policy.Vetoes = append(policy.Vetoes, "license is not commercially compatible")
	}
	if profile.FailOnUnknownLicense && result.License.Unknown {
		policy.Vetoes = append(policy.Vetoes, "license is unknown or ambiguous")
	}
	if profile.FailOnCriticalVulns && result.Security.CriticalVulnerabilities > 0 {
		policy.Vetoes = append(policy.Vetoes, "critical vulnerabilities detected")
	}
	for category, minimum := range profile.MinimumCategoryScores {
		score, ok := result.Scores.Categories[category]
		if ok && score.Score < minimum {
			policy.Thresholds = append(policy.Thresholds, fmt.Sprintf("%s below minimum %.1f", category, minimum))
		}
	}

	if len(policy.Vetoes) > 0 || len(policy.Thresholds) > 0 {
		policy.Passed = false
		policy.ExitCode = 3
	}

	result.Summary.Deterministic = strings.TrimSpace(result.Summary.Deterministic)
	return policy
}

func clamp(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 10 {
		return 10
	}
	return v
}
