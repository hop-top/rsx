package score

import (
	"fmt"
	"math"
	"strings"
	"time"

	"hop.top/rsx/internal/model"
)

var weights = map[string]float64{
	"security":        0.22,
	"maintenance":     0.18,
	"activity":        0.16,
	"adoption":        0.10,
	"community":       0.09,
	"docs":            0.08,
	"license":         0.10,
	"release_hygiene": 0.07,
}

func Build(result *model.AnalysisResult) {
	result.Scores = model.ScoreBreakdown{
		Categories: map[string]model.CategoryScore{},
		RawWeights: weights,
	}

	set := func(id, label string, score float64, reason string, metrics map[string]float64, notes ...string) {
		result.Scores.Categories[id] = model.CategoryScore{
			ID:         id,
			Label:      label,
			Score:      clamp(score),
			Weight:     weights[id],
			Multiplier: 1,
			Reason:     reason,
			Metrics:    metrics,
			Notes:      notes,
		}
	}

	docsScore := 3.0
	if result.Repo.Homepage != "" {
		docsScore += 2
	}
	if result.Maintenance.HasChangelog {
		docsScore += 1.5
	}
	if result.Maintenance.HasRoadmap {
		docsScore += 1.5
	}
	if result.Maintenance.HasMaintainerDocs {
		docsScore += 2
	}

	licenseScore := 2.0
	if !result.License.Unknown {
		licenseScore += 3
	}
	if result.License.CommercialCompatible {
		licenseScore += 4
	}
	if !result.License.Copyleft {
		licenseScore += 1
	}

	communityScore := scaleFloat(float64(result.Community.Contributors), 50, 2, 6)
	if result.Community.HasCodeOfConduct {
		communityScore += 1
	}
	if result.Community.HasSecurityPolicy {
		communityScore += 1
	}
	if result.Community.DiscordURL != "" || result.Community.RedditURL != "" || len(result.Community.SupportLinks) > 0 {
		communityScore += 1
	}

	activityScore := scaleFloat(float64(result.Activity.Stars), 10_000, 1, 3) +
		scaleFloat(float64(result.Activity.OpenPRs), 100, 0, 1) +
		scaleFloat(result.Activity.CommitCadence30d, 60, 0, 3) +
		scaleFloat(result.Activity.MergedPRVelocity30d, 40, 0, 2)
	if result.Activity.LatestMaintainerActivityAt != nil && time.Since(*result.Activity.LatestMaintainerActivityAt) < 45*24*time.Hour {
		activityScore += 1
	}

	maintenanceScore := 3.0
	if result.Maintenance.ActiveMaintainers > 1 {
		maintenanceScore += 2
	}
	if !result.Maintenance.Archived && !result.Maintenance.Disabled {
		maintenanceScore += 1
	}
	if result.Maintenance.StaleIssues < result.Activity.OpenIssues/2 {
		maintenanceScore += 2
	}
	if result.Maintenance.StalePRs < result.Activity.OpenPRs/2 {
		maintenanceScore += 1
	}
	if result.Activity.LastReleasePublishedAt != nil && time.Since(*result.Activity.LastReleasePublishedAt) < 180*24*time.Hour {
		maintenanceScore += 1
	}

	adoptionScore := scaleFloat(float64(result.Adoption.DependentsCount), 5_000, 0, 4) +
		scaleFloat(float64(result.Adoption.PackageDownloads30d), 500_000, 0, 4)
	if len(result.Adoption.RegistryPackages) > 0 {
		adoptionScore += 1
	}
	if result.Adoption.DocsHealthy {
		adoptionScore += 1
	}

	securityScore := 4.0
	for _, check := range result.Security.Checks {
		securityScore += check.Score / 20
	}
	securityScore -= float64(result.Security.CriticalVulnerabilities) * 1.5
	securityScore -= float64(result.Security.HighVulnerabilities) * 0.5
	if result.Security.HasSAST {
		securityScore += 1
	}
	if result.Security.HasFuzzing {
		securityScore += 1
	}

	releaseScore := 2.0
	if result.Activity.LastRelease != "" {
		releaseScore += 3
	}
	if result.Activity.LastReleasePublishedAt != nil && time.Since(*result.Activity.LastReleasePublishedAt) < 365*24*time.Hour {
		releaseScore += 2
	}
	if result.Security.HasSignedReleases {
		releaseScore += 1
	}
	if result.Maintenance.HasChangelog {
		releaseScore += 2
	}

	set("docs", "Docs", docsScore, "Documentation and maintainer guidance", map[string]float64{
		"has_homepage":        boolAsScore(result.Repo.Homepage != ""),
		"has_changelog":       boolAsScore(result.Maintenance.HasChangelog),
		"has_roadmap":         boolAsScore(result.Maintenance.HasRoadmap),
		"has_maintainer_docs": boolAsScore(result.Maintenance.HasMaintainerDocs),
	})
	set("license", "License", licenseScore, "Commercial fit and legal clarity", map[string]float64{
		"commercial_compatible": boolAsScore(result.License.CommercialCompatible),
		"unknown":               boolAsScore(!result.License.Unknown),
	})
	set("community", "Community", communityScore, "Contributor and support surface", map[string]float64{
		"contributors":     float64(result.Community.Contributors),
		"code_of_conduct":  boolAsScore(result.Community.HasCodeOfConduct),
		"security_policy":  boolAsScore(result.Community.HasSecurityPolicy),
		"support_channels": boolAsScore(result.Community.DiscordURL != "" || result.Community.RedditURL != ""),
	})
	set("activity", "Activity", activityScore, "Current pace of work and maintainer activity", map[string]float64{
		"stars":                  float64(result.Activity.Stars),
		"open_prs":               float64(result.Activity.OpenPRs),
		"merged_pr_velocity_30d": result.Activity.MergedPRVelocity30d,
		"commit_cadence_30d":     result.Activity.CommitCadence30d,
	})
	set("maintenance", "Maintenance", maintenanceScore, "Sustainability and freshness", map[string]float64{
		"active_maintainers": float64(result.Maintenance.ActiveMaintainers),
		"stale_issues":       float64(result.Maintenance.StaleIssues),
		"stale_prs":          float64(result.Maintenance.StalePRs),
	})
	set("adoption", "Adoption", adoptionScore, "External usage and registry reach", map[string]float64{
		"dependents":     float64(result.Adoption.DependentsCount),
		"downloads_30d":  float64(result.Adoption.PackageDownloads30d),
		"registry_count": float64(len(result.Adoption.RegistryPackages)),
	})
	set("security", "Security", securityScore, "Security posture and vulnerability evidence", map[string]float64{
		"critical_vulns": float64(result.Security.CriticalVulnerabilities),
		"high_vulns":     float64(result.Security.HighVulnerabilities),
	})
	set("release_hygiene", "Release hygiene", releaseScore, "Release cadence and publication quality", map[string]float64{
		"release_cadence_90d": result.Activity.ReleaseCadence90d,
		"signed_releases":     boolAsScore(result.Security.HasSignedReleases),
	})

	Aggregate(result)
	Summarize(result)
}

// Aggregate recomputes Overall as the weighted average of each
// category's multiplied, clamped value. Category scores themselves
// stay raw; multipliers only reweight the aggregation. A zero
// multiplier counts as neutral so hand-built results aggregate sanely.
func Aggregate(result *model.AnalysisResult) {
	var total float64
	for _, category := range result.Scores.Categories {
		multiplier := category.Multiplier
		if multiplier == 0 {
			multiplier = 1
		}
		total += clamp(category.Score*multiplier) * category.Weight
	}
	result.Scores.Overall = round1(total)
}

// Summarize rewrites the deterministic summary from the current
// scores; callers that change Overall after Build re-run it so the
// summary never quotes a stale value.
func Summarize(result *model.AnalysisResult) {
	result.Summary.Deterministic = strings.TrimSpace(fmt.Sprintf(
		"Overall score %.1f/10. Activity %.1f, maintenance %.1f, security %.1f, and license %.1f are the main decision signals.",
		result.Scores.Overall,
		result.Scores.Categories["activity"].Score,
		result.Scores.Categories["maintenance"].Score,
		result.Scores.Categories["security"].Score,
		result.Scores.Categories["license"].Score,
	))
}

func boolAsScore(v bool) float64 {
	if v {
		return 1
	}
	return 0
}

func scaleFloat(v, max, outMin, outMax float64) float64 {
	if v <= 0 {
		return outMin
	}
	if v >= max {
		return outMax
	}
	return outMin + (v/max)*(outMax-outMin)
}

func clamp(v float64) float64 {
	return math.Max(0, math.Min(10, round1(v)))
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}
