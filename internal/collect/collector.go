// Package collect gathers repository health signals through the kit
// repohost driver SPI. Signals the unified [repohost.Host] interface
// covers (repo metadata, pull requests, issues) work for every
// registered driver; provider-native extras (contributors, releases,
// content probes) come from an optional [Enricher] and degrade to
// zero values — never fabricated — on hosts without one.
package collect

import (
	"context"
	"fmt"
	"time"

	"hop.top/kit/go/integrations/repohost"

	// Drivers register themselves via init; rsx enables github and
	// gitlab.
	_ "hop.top/kit/go/integrations/repohost/github"
	_ "hop.top/kit/go/integrations/repohost/gitlab"

	"hop.top/rsx/internal/model"
	"hop.top/rsx/internal/util"
)

// sampleLimit caps list fetches, matching the page size the collector
// has always sampled.
const sampleLimit = 50

// Enricher supplies provider-native signals that sit outside the
// unified repohost SPI (contributors, releases, directory contents,
// extended repo metadata). Enrich mutates result in place and returns
// an error only for failures that must abort collection.
type Enricher interface {
	Enrich(ctx context.Context, target util.RepoTarget, result *model.AnalysisResult) error
}

// Collector derives portable signals from a [repohost.Host] and
// optionally layers provider-native enrichment on top.
type Collector struct {
	host     repohost.Host
	enricher Enricher
}

// New returns a Collector over host. enricher may be nil; portable
// signals are then the whole result.
func New(host repohost.Host, enricher Enricher) *Collector {
	return &Collector{host: host, enricher: enricher}
}

// Collect gathers signals for target. Sub-fetches stay best-effort
// for transient failures, but an auth rejection is systemic: every
// remaining call fails the same way, so collection aborts instead of
// scoring on partial data.
func (c *Collector) Collect(ctx context.Context, target util.RepoTarget) (model.AnalysisResult, error) {
	var result model.AnalysisResult
	result.ObservedAt = time.Now().UTC()

	repoPath := target.Owner + "/" + target.Name
	repoMeta, err := c.host.GetRepo(ctx, repoPath)
	if err != nil {
		return result, err
	}
	result.Repo = model.RepoRef{
		Owner:    target.Owner,
		Name:     target.Name,
		URL:      repoURL(repoMeta, target),
		Private:  repoMeta.Private,
		Archived: rawBool(repoMeta.Raw, "archived"),
	}

	both := repohost.Filter{Open: true, Closed: true, Limit: sampleLimit}
	prs, err := c.host.ListPullRequests(ctx, repoPath, both)
	if IsAuthError(err) {
		return result, err
	}
	issues, err := c.host.ListIssues(ctx, repoPath, both)
	if IsAuthError(err) {
		return result, err
	}

	// Time-to-first-response and issue response rate are deliberately
	// not reported: both need comment timelines the sampled fetches do
	// not include, and a constant standing in for a measurement is a
	// fabrication. Absent beats faked.
	result.Activity.OpenIssues = countOpenIssues(issues)
	result.Activity.OpenPRs = countOpenPRs(prs)
	result.Activity.MergedPRVelocity30d = mergedPRVelocity(prs, 30*24*time.Hour)
	result.Activity.TimeToMergeHours = avgMergeTime(prs)
	result.Activity.IssueCloseRate30d = issueCloseRate(issues, 30*24*time.Hour)
	result.Activity.CommitCadence30d = mergedPRVelocity(prs, 30*24*time.Hour)
	if lastMerged := latestMergedPR(prs); lastMerged != nil {
		result.Activity.LatestAcceptedContributionAt = lastMerged
		result.Activity.LatestMaintainerActivityAt = lastMerged
	}

	result.Maintenance.Archived = result.Repo.Archived
	result.Maintenance.StaleIssues = countStaleIssues(issues, 90*24*time.Hour)
	result.Maintenance.StalePRs = countStalePRs(prs, 90*24*time.Hour)

	result.Security.Checks = []model.SecurityCheck{repositoryVisibilityCheck(result.Repo)}

	appendPortableEvidence(&result, target.Provider)

	// License facts come from provider-native enrichment; without it
	// the license is genuinely unknown.
	result.License.Unknown = true
	result.License.RiskNotes = append(result.License.RiskNotes,
		"license is unknown or ambiguous",
		"license may not be suitable for commercial use",
	)

	if c.enricher != nil {
		if err := c.enricher.Enrich(ctx, target, &result); err != nil {
			return result, err
		}
	}
	ensureAdvisoryEvidence(&result)
	return result, nil
}

func repoURL(repoMeta repohost.Repo, target util.RepoTarget) string {
	if repoMeta.HTMLURL != "" {
		return repoMeta.HTMLURL
	}
	return target.URL
}

func rawBool(raw map[string]any, key string) bool {
	v, ok := raw[key].(bool)
	return ok && v
}

func countOpenPRs(prs []repohost.PullRequest) int {
	var n int
	for _, pr := range prs {
		if pr.State == "open" {
			n++
		}
	}
	return n
}

func countOpenIssues(issues []repohost.Issue) int {
	var n int
	for _, issue := range issues {
		if issue.State == "open" {
			n++
		}
	}
	return n
}

// mergedAt approximates a PR's merge time. The unified SPI carries no
// merged-at timestamp; UpdatedAt is the closest observable proxy on a
// merged PR.
func mergedAt(pr repohost.PullRequest) time.Time {
	return pr.UpdatedAt
}

func mergedPRVelocity(prs []repohost.PullRequest, within time.Duration) float64 {
	cutoff := time.Now().Add(-within)
	var n int
	for _, pr := range prs {
		if pr.State == "merged" && mergedAt(pr).After(cutoff) {
			n++
		}
	}
	return float64(n)
}

func latestMergedPR(prs []repohost.PullRequest) *time.Time {
	var latest *time.Time
	for _, pr := range prs {
		if pr.State != "merged" {
			continue
		}
		t := mergedAt(pr)
		if latest == nil || t.After(*latest) {
			latest = &t
		}
	}
	return latest
}

func avgMergeTime(prs []repohost.PullRequest) float64 {
	var total, count float64
	for _, pr := range prs {
		if pr.State != "merged" {
			continue
		}
		total += mergedAt(pr).Sub(pr.CreatedAt).Hours()
		count++
	}
	if count == 0 {
		return 0
	}
	return total / count
}

func issueCloseRate(issues []repohost.Issue, within time.Duration) float64 {
	cutoff := time.Now().Add(-within)
	var total, closed float64
	for _, issue := range issues {
		if issue.CreatedAt.Before(cutoff) {
			continue
		}
		total++
		if issue.State == "closed" {
			closed++
		}
	}
	if total == 0 {
		return 0
	}
	return closed / total
}

func countStaleIssues(issues []repohost.Issue, age time.Duration) int {
	cutoff := time.Now().Add(-age)
	var n int
	for _, issue := range issues {
		if issue.State != "closed" && issue.CreatedAt.Before(cutoff) {
			n++
		}
	}
	return n
}

func countStalePRs(prs []repohost.PullRequest, age time.Duration) int {
	cutoff := time.Now().Add(-age)
	var n int
	for _, pr := range prs {
		if pr.State == "open" && pr.CreatedAt.Before(cutoff) {
			n++
		}
	}
	return n
}

// repositoryVisibilityCheck scores the fetched visibility state
// instead of asserting a constant: an archived repository receives no
// security maintenance, and a private one gets no external scrutiny.
func repositoryVisibilityCheck(repo model.RepoRef) model.SecurityCheck {
	check := model.SecurityCheck{Name: "repository_visibility"}
	switch {
	case repo.Archived:
		check.Score = 2
		check.Status = "archived"
		check.Details = []string{"repository is archived; no active security maintenance"}
	case repo.Private:
		check.Score = 6
		check.Status = "private"
		check.Details = []string{"repository is private; limited external scrutiny"}
	default:
		check.Score = 10
		check.Status = "ok"
	}
	return check
}

// appendPortableEvidence records provenance for every populated
// portable signal: source endpoint, sample window, confidence, and an
// explicit proxy flag with the derivation spelled out where the value
// is a stand-in rather than a measurement.
func appendPortableEvidence(result *model.AnalysisResult, provider string) {
	observed := result.ObservedAt
	prSource := provider + "/pulls"
	issueSource := provider + "/issues"
	prWindow := fmt.Sprintf("latest %d PRs", sampleLimit)
	issueWindow := fmt.Sprintf("latest %d issues", sampleLimit)

	add := func(key, value, source, window, method string, confidence float64, proxy bool) {
		result.Evidence = append(result.Evidence, model.Evidence{
			Type:         provider,
			Key:          key,
			Value:        value,
			Source:       source,
			Method:       method,
			SampleWindow: window,
			Proxy:        proxy,
			ObservedAt:   &observed,
			Confidence:   confidence,
		})
	}

	activity := result.Activity
	if activity.OpenPRs > 0 {
		add("open_prs", fmt.Sprintf("%d", activity.OpenPRs), prSource, prWindow, "", 0.9, false)
	}
	if activity.OpenIssues > 0 {
		add("open_issues", fmt.Sprintf("%d", activity.OpenIssues), issueSource, issueWindow, "", 0.9, false)
	}
	if activity.MergedPRVelocity30d > 0 {
		add("merged_pr_velocity_30d", fmt.Sprintf("%g", activity.MergedPRVelocity30d), prSource, prWindow,
			"merge time approximated by PR last-update timestamp", 0.8, false)
	}
	if activity.TimeToMergeHours > 0 {
		add("time_to_merge_hours", fmt.Sprintf("%.1f", activity.TimeToMergeHours), prSource, prWindow,
			"merge time approximated by PR last-update timestamp", 0.8, false)
	}
	if activity.IssueCloseRate30d > 0 {
		add("issue_close_rate_30d", fmt.Sprintf("%.2f", activity.IssueCloseRate30d), issueSource, issueWindow, "", 0.9, false)
	}
	if activity.CommitCadence30d > 0 {
		add("commit_cadence_30d", fmt.Sprintf("%g", activity.CommitCadence30d), prSource, prWindow,
			"merged-PR velocity stand-in; commits not sampled", 0.4, true)
	}
	if activity.LatestMaintainerActivityAt != nil {
		add("latest_maintainer_activity_at", activity.LatestMaintainerActivityAt.Format(time.RFC3339), prSource, prWindow,
			"last merged-PR update stand-in; maintainer actions not sampled", 0.5, true)
	}
	if activity.LatestAcceptedContributionAt != nil {
		add("latest_accepted_contribution_at", activity.LatestAcceptedContributionAt.Format(time.RFC3339), prSource, prWindow,
			"last merged-PR update timestamp", 0.8, false)
	}
	if result.Maintenance.StaleIssues > 0 {
		add("stale_issues", fmt.Sprintf("%d", result.Maintenance.StaleIssues), issueSource, issueWindow, "", 0.9, false)
	}
	if result.Maintenance.StalePRs > 0 {
		add("stale_prs", fmt.Sprintf("%d", result.Maintenance.StalePRs), prSource, prWindow, "", 0.9, false)
	}
}
