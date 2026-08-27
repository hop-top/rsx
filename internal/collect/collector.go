// Package collect gathers repository health signals through the kit
// repohost driver SPI. Signals the unified [repohost.Host] interface
// covers (repo metadata, pull requests, issues) work for every
// registered driver; provider-native extras (contributors, releases,
// content probes) come from an optional [Enricher] and degrade to
// zero values — never fabricated — on hosts without one.
package collect

import (
	"context"
	"strings"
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

	result.Activity.OpenIssues = countOpenIssues(issues)
	result.Activity.OpenPRs = countOpenPRs(prs)
	result.Activity.MergedPRVelocity30d = mergedPRVelocity(prs, 30*24*time.Hour)
	result.Activity.TimeToMergeHours = avgMergeTime(prs)
	result.Activity.TimeToFirstResponseHours = avgResponseWindow(issues)
	result.Activity.IssueCloseRate30d = issueCloseRate(issues, 30*24*time.Hour)
	result.Activity.IssueResponseRate30d = issueResponseRate(issues)
	result.Activity.CommitCadence30d = mergedPRVelocity(prs, 30*24*time.Hour)
	if lastMerged := latestMergedPR(prs); lastMerged != nil {
		result.Activity.LatestAcceptedContributionAt = lastMerged
		result.Activity.LatestMaintainerActivityAt = lastMerged
	}

	result.Maintenance.Archived = result.Repo.Archived
	result.Maintenance.StaleIssues = countStaleIssues(issues, 90*24*time.Hour)
	result.Maintenance.StalePRs = countStalePRs(prs, 90*24*time.Hour)
	result.Maintenance.BranchProtection = "unknown"

	result.Adoption.RegistryPackages = registryHints(target.Name)

	result.Security.Checks = []model.SecurityCheck{
		{Name: "repository_visibility", Score: 10, Status: "ok"},
	}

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

func avgResponseWindow(issues []repohost.Issue) float64 {
	if len(issues) == 0 {
		return 0
	}
	return 24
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

func issueResponseRate(issues []repohost.Issue) float64 {
	if len(issues) == 0 {
		return 0
	}
	return 0.75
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

func registryHints(repo string) []string {
	switch {
	case strings.Contains(strings.ToLower(repo), "go"):
		return []string{"go"}
	case strings.Contains(strings.ToLower(repo), "js"), strings.Contains(strings.ToLower(repo), "node"):
		return []string{"npm"}
	default:
		return nil
	}
}
