package output

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"hop.top/rsx/internal/model"
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86"))
	goodStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	badStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	mutedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
)

func AnalysisPretty(result model.AnalysisResult) string {
	var b strings.Builder
	status := goodStyle.Render("PASS")
	if !result.Policy.Passed {
		status = badStyle.Render("FAIL")
	}
	fmt.Fprintf(&b, "%s\n", titleStyle.Render(result.Repo.Owner+"/"+result.Repo.Name))
	fmt.Fprintf(&b, "%s  score %.1f/10  mode %s  policy %s\n", status, result.Scores.Overall, result.Mode, result.Policy.Profile)
	if result.Repo.Description != "" {
		fmt.Fprintf(&b, "%s\n", mutedStyle.Render(result.Repo.Description))
	}
	fmt.Fprintf(&b, "stars %d  forks %d  open issues %d  open PRs %d\n",
		result.Activity.Stars, result.Activity.Forks, result.Activity.OpenIssues, result.Activity.OpenPRs)
	fmt.Fprintf(&b, "latest release %s  contributors %d  maintainers %d\n",
		valueOr(result.Activity.LastRelease, "n/a"), result.Community.Contributors, result.Maintenance.ActiveMaintainers)
	fmt.Fprintf(&b, "\n%s\n", result.Summary.Deterministic)
	if result.Summary.Recommendation != "" {
		fmt.Fprintf(&b, "%s\n", result.Summary.Recommendation)
	}
	fmt.Fprintf(&b, "\nCategories\n")

	keys := make([]string, 0, len(result.Scores.Categories))
	for key := range result.Scores.Categories {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		category := result.Scores.Categories[key]
		fmt.Fprintf(&b, "  %-16s %.1f  %s\n", category.Label, category.Score, category.Reason)
	}

	if len(result.Policy.Vetoes) > 0 {
		fmt.Fprintf(&b, "\nVetoes\n")
		for _, veto := range result.Policy.Vetoes {
			fmt.Fprintf(&b, "  - %s\n", veto)
		}
	}
	return b.String()
}

func AnalysisMarkdown(result model.AnalysisResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s/%s\n\n", result.Repo.Owner, result.Repo.Name)
	fmt.Fprintf(&b, "- Score: %.1f/10\n", result.Scores.Overall)
	fmt.Fprintf(&b, "- Policy: %s\n", result.Policy.Profile)
	fmt.Fprintf(&b, "- Passed: %t\n", result.Policy.Passed)
	fmt.Fprintf(&b, "- Open issues: %d\n", result.Activity.OpenIssues)
	fmt.Fprintf(&b, "- Open PRs: %d\n", result.Activity.OpenPRs)
	fmt.Fprintf(&b, "\n## Summary\n\n%s\n", result.Summary.Deterministic)
	return b.String()
}

func JSON(v any) (string, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func ScanPretty(result model.ScanResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", titleStyle.Render("Audit "+result.Path))
	fmt.Fprintf(&b, "manifests %d  dependencies %d  unresolved %d\n", len(result.Manifests), len(result.Dependencies), len(result.Unresolved))
	for _, analysis := range result.Analyses {
		fmt.Fprintf(&b, "  %-32s %.1f\n", analysis.Repo.Owner+"/"+analysis.Repo.Name, analysis.Scores.Overall)
	}
	if len(result.PolicyFailures) > 0 {
		fmt.Fprintf(&b, "\nPolicy failures\n")
		for _, failure := range result.PolicyFailures {
			fmt.Fprintf(&b, "  - %s\n", failure)
		}
	}
	return b.String()
}

func MultiAnalysisPretty(results []model.AnalysisResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", titleStyle.Render("Analysis summary"))
	fmt.Fprintf(&b, "%-30s %-6s %-8s %-8s %-8s\n", "repo", "score", "policy", "issues", "prs")
	for _, result := range results {
		status := "pass"
		if !result.Policy.Passed {
			status = "fail"
		}
		fmt.Fprintf(&b, "%-30s %-6.1f %-8s %-8d %-8d\n",
			result.Repo.Owner+"/"+result.Repo.Name,
			result.Scores.Overall,
			status,
			result.Activity.OpenIssues,
			result.Activity.OpenPRs,
		)
	}
	return b.String()
}

func ComparePretty(result model.CompareResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", titleStyle.Render("Comparison"))
	fmt.Fprintf(&b, "%-30s %-6s %-10s %-10s %-10s %-10s\n", "repo", "score", "security", "activity", "maint", "license")
	for _, item := range result.Results {
		fmt.Fprintf(&b, "%-30s %-6.1f %-10.1f %-10.1f %-10.1f %-10.1f\n",
			item.Repo.Owner+"/"+item.Repo.Name,
			item.Scores.Overall,
			item.Scores.Categories["security"].Score,
			item.Scores.Categories["activity"].Score,
			item.Scores.Categories["maintenance"].Score,
			item.Scores.Categories["license"].Score,
		)
	}
	if result.Best != "" || result.Worst != "" {
		fmt.Fprintf(&b, "\nbest  %s\nworst %s\n", valueOr(result.Best, "n/a"), valueOr(result.Worst, "n/a"))
	}
	return b.String()
}

func valueOr(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}
