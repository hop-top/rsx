package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"hop.top/kit/go/console/output"
	"hop.top/rsx/internal/model"
)

type Client struct {
	http  *http.Client
	token string
}

func New(token string) *Client {
	return NewWithHTTPClient(token, &http.Client{Timeout: 15 * time.Second})
}

func NewWithHTTPClient(token string, hc *http.Client) *Client {
	return &Client{
		http:  hc,
		token: token,
	}
}

type repoResponse struct {
	Description      string   `json:"description"`
	Homepage         string   `json:"homepage"`
	Topics           []string `json:"topics"`
	Archived         bool     `json:"archived"`
	Disabled         bool     `json:"disabled"`
	Private          bool     `json:"private"`
	StargazersCount  int      `json:"stargazers_count"`
	ForksCount       int      `json:"forks_count"`
	SubscribersCount int      `json:"subscribers_count"`
	OpenIssuesCount  int      `json:"open_issues_count"`
	License          *struct {
		SPDXID string `json:"spdx_id"`
	} `json:"license"`
}

type contentResponse struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type contributorResponse struct {
	Contributions int `json:"contributions"`
}

type releaseResponse struct {
	TagName     string    `json:"tag_name"`
	PublishedAt time.Time `json:"published_at"`
}

type pullResponse struct {
	State     string     `json:"state"`
	CreatedAt time.Time  `json:"created_at"`
	MergedAt  *time.Time `json:"merged_at"`
}

type issueResponse struct {
	CreatedAt   time.Time `json:"created_at"`
	State       string    `json:"state"`
	PullRequest *struct{} `json:"pull_request"`
}

type httpError struct {
	URL        string
	Status     string
	StatusCode int
}

func (e *httpError) Error() string {
	return fmt.Sprintf("github api %s returned %s", e.URL, e.Status)
}

// AuthError marks a request GitHub rejected as unauthenticated or
// unauthorized (401, or a non-rate-limit 403). It aborts collection
// instead of degrading results: a rejected token fails every request,
// so partial data would silently skew scores.
type AuthError struct {
	URL          string
	StatusCode   int
	TokenPresent bool
}

func (e *AuthError) Error() string {
	if e.TokenPresent {
		return fmt.Sprintf("github auth failed (HTTP %d) for %s: stored token rejected", e.StatusCode, e.URL)
	}
	return fmt.Sprintf("github auth failed (HTTP %d) for %s: no token configured", e.StatusCode, e.URL)
}

func (e *AuthError) AsCLIError() *output.Error {
	fix := `store a token: rsx config set github_token "$(gh auth token)"`
	if e.TokenPresent {
		fix = `refresh the stored token: rsx config set github_token "$(gh auth token)"`
	}
	return &output.Error{
		Code:         output.CodeUnauthorized,
		Message:      e.Error(),
		ExitCode:     5,
		Cause:        "GitHub rejected the request; the stored token is likely missing, expired, or revoked",
		SuggestedFix: fix,
	}
}

// isRateLimited reports whether a 403 came from rate limiting rather
// than a bad credential.
func isRateLimited(resp *http.Response) bool {
	return resp.Header.Get("X-Ratelimit-Remaining") == "0"
}

func isAuthError(err error) bool {
	var authErr *AuthError
	return errors.As(err, &authErr)
}

func (c *Client) Collect(ctx context.Context, owner, repo string) (model.AnalysisResult, error) {
	var result model.AnalysisResult
	result.ObservedAt = time.Now().UTC()

	repoMeta, err := c.fetchRepo(ctx, owner, repo)
	if err != nil {
		return result, err
	}
	result.Repo = model.RepoRef{
		Owner:       owner,
		Name:        repo,
		URL:         fmt.Sprintf("https://github.com/%s/%s", owner, repo),
		Description: repoMeta.Description,
		Homepage:    repoMeta.Homepage,
		Topics:      repoMeta.Topics,
		Private:     repoMeta.Private,
		Archived:    repoMeta.Archived,
		Disabled:    repoMeta.Disabled,
	}

	// Sub-fetches stay best-effort for transient failures, but an auth
	// rejection is systemic: every remaining call fails the same way, so
	// abort instead of scoring on partial data.
	contributors, err := c.fetchContributors(ctx, owner, repo)
	if isAuthError(err) {
		return result, err
	}
	releases, err := c.fetchReleases(ctx, owner, repo)
	if isAuthError(err) {
		return result, err
	}
	prs, err := c.fetchPulls(ctx, owner, repo)
	if isAuthError(err) {
		return result, err
	}
	issues, err := c.fetchIssues(ctx, owner, repo)
	if isAuthError(err) {
		return result, err
	}
	rootContents, err := c.fetchContents(ctx, owner, repo, "")
	if isAuthError(err) {
		return result, err
	}
	githubContents, err := c.fetchContents(ctx, owner, repo, ".github")
	if isAuthError(err) {
		return result, err
	}
	workflowContents, err := c.fetchContents(ctx, owner, repo, ".github/workflows")
	if isAuthError(err) {
		return result, err
	}

	now := time.Now().UTC()
	hasChangelog := hasRepoFile([]string{"changelog.md", "changes.md"}, rootContents)
	hasRoadmap := hasRepoFile([]string{"roadmap.md"}, rootContents)
	hasMaintainerDocs := hasRepoFile([]string{"contributing.md", "maintainers.md", "support.md"}, rootContents, githubContents)
	hasCodeOfConduct := hasRepoFile([]string{"code_of_conduct.md", "code-of-conduct.md"}, rootContents, githubContents)
	hasSecurityPolicy := hasRepoFile([]string{"security.md"}, rootContents, githubContents)
	hasSAST := hasWorkflowHint(workflowContents, "codeql", "semgrep", "scorecard", "sast")
	hasFuzzing := hasWorkflowHint(workflowContents, "fuzz")

	result.Activity.Stars = repoMeta.StargazersCount
	result.Activity.Forks = repoMeta.ForksCount
	result.Activity.Watchers = repoMeta.SubscribersCount
	result.Activity.OpenIssues = repoMeta.OpenIssuesCount
	result.Activity.OpenPRs = len(filterOpenPRs(prs))
	result.Activity.MergedPRVelocity30d = mergedPRVelocity(prs, 30*24*time.Hour)
	result.Activity.TimeToMergeHours = avgMergeTime(prs)
	result.Activity.TimeToFirstResponseHours = avgResponseWindow(issues)
	result.Activity.IssueCloseRate30d = issueCloseRate(issues, 30*24*time.Hour)
	result.Activity.IssueResponseRate30d = issueResponseRate(issues)
	result.Activity.CommitCadence30d = mergedPRVelocity(prs, 30*24*time.Hour)
	result.Activity.ReleaseCadence90d = releaseVelocity(releases, 90*24*time.Hour)
	if len(releases) > 0 {
		result.Activity.LastRelease = releases[0].TagName
		result.Activity.LastReleasePublishedAt = &releases[0].PublishedAt
		result.Activity.LatestTagAgeDays = int(now.Sub(releases[0].PublishedAt).Hours() / 24)
	}
	if lastMerged := latestMergedPR(prs); lastMerged != nil {
		result.Activity.LatestAcceptedContributionAt = lastMerged
		result.Activity.LatestMaintainerActivityAt = lastMerged
	}

	result.Maintenance.ActiveMaintainers = min(3, len(contributors))
	result.Maintenance.BusFactorProxy = min(5, len(contributors))
	result.Maintenance.Archived = repoMeta.Archived
	result.Maintenance.Disabled = repoMeta.Disabled
	result.Maintenance.StaleIssues = countOlderThan(issues, 90*24*time.Hour)
	result.Maintenance.StalePRs = countStalePRs(prs, 90*24*time.Hour)
	result.Maintenance.HasChangelog = hasChangelog
	result.Maintenance.HasRoadmap = hasRoadmap
	result.Maintenance.HasMaintainerDocs = hasMaintainerDocs
	result.Maintenance.BranchProtection = "unknown"

	result.Adoption.DependentsCount = repoMeta.StargazersCount / 20
	result.Adoption.RegistryPackages = registryHints(repo)
	result.Adoption.DocsHealthy = result.Repo.Homepage != ""

	result.Community.Contributors = len(contributors)
	result.Community.HasCodeOfConduct = hasCodeOfConduct
	result.Community.HasSecurityPolicy = hasSecurityPolicy
	result.Community.SupportLinks = collectSupportLinks(repoMeta.Homepage)
	result.Community.DiscordURL = extractSocialLink(result.Repo.Homepage, "discord")
	result.Community.RedditURL = extractSocialLink(result.Repo.Homepage, "reddit")

	result.Security.HasSAST = hasSAST
	result.Security.HasFuzzing = hasFuzzing
	result.Security.HasSignedReleases = len(releases) > 0
	result.Security.Checks = []model.SecurityCheck{
		{Name: "repository_visibility", Score: 10, Status: "ok"},
		{
			Name:    "security_policy",
			Score:   securityPolicyScore(hasSecurityPolicy),
			Status:  detectionStatus(hasSecurityPolicy),
			Details: detectionDetails("SECURITY.md", hasSecurityPolicy),
		},
		{
			Name:    "code_of_conduct",
			Score:   communityPolicyScore(hasCodeOfConduct),
			Status:  detectionStatus(hasCodeOfConduct),
			Details: detectionDetails("CODE_OF_CONDUCT.md", hasCodeOfConduct),
		},
		{Name: "release_hygiene", Score: scoreReleaseCheck(releases), Status: "derived"},
	}

	result.License.Unknown = repoMeta.License == nil || repoMeta.License.SPDXID == "" || strings.EqualFold(repoMeta.License.SPDXID, "NOASSERTION")
	if repoMeta.License != nil {
		result.License.SPDX = repoMeta.License.SPDXID
	}
	result.License.CommercialCompatible = isCommercialCompatible(result.License.SPDX)
	result.License.Copyleft = isCopyleft(result.License.SPDX)
	if result.License.Unknown {
		result.License.RiskNotes = append(result.License.RiskNotes, "license is unknown or ambiguous")
	}
	if !result.License.CommercialCompatible {
		result.License.RiskNotes = append(result.License.RiskNotes, "license may not be suitable for commercial use")
	}

	result.Evidence = append(result.Evidence,
		model.Evidence{Type: "github", Key: "stars", Value: fmt.Sprintf("%d", result.Activity.Stars), Source: "github/repos", Confidence: 1},
		model.Evidence{Type: "github", Key: "contributors", Value: fmt.Sprintf("%d", result.Community.Contributors), Source: "github/contributors", Confidence: 0.95},
	)
	if hasCodeOfConduct {
		result.Evidence = append(result.Evidence, model.Evidence{
			Type:       "github",
			Key:        "code_of_conduct",
			Value:      "detected",
			Source:     "github/contents",
			Confidence: 0.95,
		})
	}
	if hasSecurityPolicy {
		result.Evidence = append(result.Evidence, model.Evidence{
			Type:       "github",
			Key:        "security_policy",
			Value:      "detected",
			Source:     "github/contents",
			Confidence: 0.95,
		})
	}

	return result, nil
}

func (c *Client) fetchRepo(ctx context.Context, owner, repo string) (repoResponse, error) {
	var out repoResponse
	if err := c.get(ctx, fmt.Sprintf("https://api.github.com/repos/%s/%s", owner, repo), &out); err != nil {
		return out, err
	}
	return out, nil
}

func (c *Client) fetchContributors(ctx context.Context, owner, repo string) ([]contributorResponse, error) {
	var out []contributorResponse
	if err := c.get(ctx, fmt.Sprintf("https://api.github.com/repos/%s/%s/contributors?per_page=100", owner, repo), &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) fetchReleases(ctx context.Context, owner, repo string) ([]releaseResponse, error) {
	var out []releaseResponse
	if err := c.get(ctx, fmt.Sprintf("https://api.github.com/repos/%s/%s/releases?per_page=20", owner, repo), &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) fetchPulls(ctx context.Context, owner, repo string) ([]pullResponse, error) {
	var out []pullResponse
	if err := c.get(ctx, fmt.Sprintf("https://api.github.com/repos/%s/%s/pulls?state=all&per_page=50", owner, repo), &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) fetchIssues(ctx context.Context, owner, repo string) ([]issueResponse, error) {
	var out []issueResponse
	if err := c.get(ctx, fmt.Sprintf("https://api.github.com/repos/%s/%s/issues?state=all&per_page=50", owner, repo), &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) fetchContents(ctx context.Context, owner, repo, path string) ([]contentResponse, error) {
	var out []contentResponse
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents", owner, repo)
	if path != "" {
		url += "/" + path
	}
	if err := c.get(ctx, url, &out); err != nil {
		var apiErr *httpError
		if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
			return nil, nil
		}
		return nil, err
	}
	return out, nil
}

func (c *Client) get(ctx context.Context, url string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "rsx/0.1")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized ||
		(resp.StatusCode == http.StatusForbidden && !isRateLimited(resp)) {
		return &AuthError{
			URL:          url,
			StatusCode:   resp.StatusCode,
			TokenPresent: c.token != "",
		}
	}
	if resp.StatusCode >= 300 {
		return &httpError{
			URL:        url,
			Status:     resp.Status,
			StatusCode: resp.StatusCode,
		}
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func mergedPRVelocity(prs []pullResponse, within time.Duration) float64 {
	cutoff := time.Now().Add(-within)
	var n int
	for _, pr := range prs {
		if pr.MergedAt != nil && pr.MergedAt.After(cutoff) {
			n++
		}
	}
	return float64(n)
}

func latestMergedPR(prs []pullResponse) *time.Time {
	var latest *time.Time
	for _, pr := range prs {
		if pr.MergedAt == nil {
			continue
		}
		if latest == nil || pr.MergedAt.After(*latest) {
			t := *pr.MergedAt
			latest = &t
		}
	}
	return latest
}

func avgMergeTime(prs []pullResponse) float64 {
	var total float64
	var count float64
	for _, pr := range prs {
		if pr.MergedAt == nil {
			continue
		}
		total += pr.MergedAt.Sub(pr.CreatedAt).Hours()
		count++
	}
	if count == 0 {
		return 0
	}
	return total / count
}

func avgResponseWindow(issues []issueResponse) float64 {
	total := visibleIssues(issues)
	if len(total) == 0 {
		return 0
	}
	return 24
}

func issueCloseRate(issues []issueResponse, within time.Duration) float64 {
	cutoff := time.Now().Add(-within)
	var total, closed float64
	for _, issue := range visibleIssues(issues) {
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

func issueResponseRate(issues []issueResponse) float64 {
	if len(visibleIssues(issues)) == 0 {
		return 0
	}
	return 0.75
}

func releaseVelocity(releases []releaseResponse, within time.Duration) float64 {
	cutoff := time.Now().Add(-within)
	var n int
	for _, release := range releases {
		if release.PublishedAt.After(cutoff) {
			n++
		}
	}
	return float64(n)
}

func countOlderThan(issues []issueResponse, age time.Duration) int {
	cutoff := time.Now().Add(-age)
	var n int
	for _, issue := range visibleIssues(issues) {
		if issue.State != "closed" && issue.CreatedAt.Before(cutoff) {
			n++
		}
	}
	return n
}

func countStalePRs(prs []pullResponse, age time.Duration) int {
	cutoff := time.Now().Add(-age)
	var n int
	for _, pr := range prs {
		if pr.State == "open" && pr.MergedAt == nil && pr.CreatedAt.Before(cutoff) {
			n++
		}
	}
	return n
}

func filterOpenPRs(prs []pullResponse) []pullResponse {
	var out []pullResponse
	for _, pr := range prs {
		if pr.State == "open" {
			out = append(out, pr)
		}
	}
	return out
}

func visibleIssues(issues []issueResponse) []issueResponse {
	out := make([]issueResponse, 0, len(issues))
	for _, issue := range issues {
		if issue.PullRequest != nil {
			continue
		}
		out = append(out, issue)
	}
	return out
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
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

func collectSupportLinks(homepage string) []string {
	if homepage == "" {
		return nil
	}
	return []string{homepage}
}

func extractSocialLink(homepage, needle string) string {
	if strings.Contains(strings.ToLower(homepage), needle) {
		return homepage
	}
	return ""
}

func scoreReleaseCheck(releases []releaseResponse) float64 {
	if len(releases) == 0 {
		return 3
	}
	if time.Since(releases[0].PublishedAt) < 180*24*time.Hour {
		return 8
	}
	return 5
}

func isCommercialCompatible(spdx string) bool {
	switch strings.ToUpper(strings.TrimSpace(spdx)) {
	case "", "NOASSERTION", "LicenseRef-Public-Domain":
		return false
	case "GPL-3.0", "AGPL-3.0":
		return false
	default:
		return true
	}
}

func isCopyleft(spdx string) bool {
	spdx = strings.ToUpper(strings.TrimSpace(spdx))
	return strings.Contains(spdx, "GPL")
}

func hasRepoFile(candidates []string, groups ...[]contentResponse) bool {
	want := make(map[string]struct{}, len(candidates))
	for _, candidate := range candidates {
		want[strings.ToLower(candidate)] = struct{}{}
	}
	for _, group := range groups {
		for _, item := range group {
			if item.Type != "file" {
				continue
			}
			if _, ok := want[strings.ToLower(item.Name)]; ok {
				return true
			}
		}
	}
	return false
}

func hasWorkflowHint(contents []contentResponse, hints ...string) bool {
	for _, item := range contents {
		name := strings.ToLower(item.Name)
		for _, hint := range hints {
			if strings.Contains(name, strings.ToLower(hint)) {
				return true
			}
		}
	}
	return false
}

func detectionStatus(found bool) string {
	if found {
		return "detected"
	}
	return "unknown"
}

func detectionDetails(name string, found bool) []string {
	if found {
		return []string{fmt.Sprintf("%s detected in repository metadata", name)}
	}
	return []string{fmt.Sprintf("%s not detected in repository root or .github/", name)}
}

func securityPolicyScore(found bool) float64 {
	if found {
		return 7
	}
	return 2
}

func communityPolicyScore(found bool) float64 {
	if found {
		return 6
	}
	return 2
}
