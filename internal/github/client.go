// Package github holds the GitHub-native enrichment path: REST calls
// for signals the unified repohost SPI does not cover (extended repo
// metadata, contributors, releases, directory-content probes). The
// portable signals come from the kit repohost github driver via
// [hop.top/rsx/internal/collect].
package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"hop.top/kit/go/integrations/repohost"
	"hop.top/rsx/internal/collect"
	"hop.top/rsx/internal/model"
	"hop.top/rsx/internal/util"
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

type httpError struct {
	URL        string
	Status     string
	StatusCode int
}

func (e *httpError) Error() string {
	return fmt.Sprintf("github api %s returned %s", e.URL, e.Status)
}

// AuthError is the typed auth-rejection error shared with the
// host-agnostic collector; the alias keeps the historical
// github.AuthError identity for existing callers.
type AuthError = collect.AuthError

// Collect gathers the full GitHub signal set: portable signals
// through the kit repohost github driver, GitHub-native extras
// through this client's REST enrichment.
func (c *Client) Collect(ctx context.Context, owner, repo string) (model.AnalysisResult, error) {
	host, err := c.repoHost(ctx)
	if err != nil {
		return model.AnalysisResult{}, err
	}
	target := util.RepoTarget{
		Provider: "github",
		Host:     "github.com",
		Owner:    owner,
		Name:     repo,
		URL:      fmt.Sprintf("https://github.com/%s/%s", owner, repo),
	}
	return collect.New(host, c).Collect(ctx, target)
}

// repoHost opens the kit repohost github driver over this client's
// transport, wrapped so auth rejections surface as typed *AuthError
// values (the driver SDK swallows HTTP status codes otherwise).
func (c *Client) repoHost(ctx context.Context) (repohost.Host, error) {
	hc := *c.http
	hc.Transport = collect.NewAuthTransport(c.http.Transport, "github", c.token != "")
	return repohost.Open(ctx, repohost.Config{
		Provider:   "github",
		Token:      c.token,
		HTTPClient: &hc,
	})
}

// Enrich implements [collect.Enricher] with the GitHub-native REST
// signals the repohost SPI does not cover.
func (c *Client) Enrich(ctx context.Context, target util.RepoTarget, result *model.AnalysisResult) error {
	owner, repo := target.Owner, target.Name

	repoMeta, err := c.fetchRepo(ctx, owner, repo)
	if err != nil {
		return err
	}
	result.Repo.Description = repoMeta.Description
	result.Repo.Homepage = repoMeta.Homepage
	result.Repo.Topics = repoMeta.Topics
	result.Repo.Private = repoMeta.Private
	result.Repo.Archived = repoMeta.Archived
	result.Repo.Disabled = repoMeta.Disabled

	// Sub-fetches stay best-effort for transient failures, but an auth
	// rejection is systemic: every remaining call fails the same way, so
	// abort instead of scoring on partial data.
	contributors, err := c.fetchContributors(ctx, owner, repo)
	if collect.IsAuthError(err) {
		return err
	}
	releases, err := c.fetchReleases(ctx, owner, repo)
	if collect.IsAuthError(err) {
		return err
	}
	rootContents, err := c.fetchContents(ctx, owner, repo, "")
	if collect.IsAuthError(err) {
		return err
	}
	githubContents, err := c.fetchContents(ctx, owner, repo, ".github")
	if collect.IsAuthError(err) {
		return err
	}
	workflowContents, err := c.fetchContents(ctx, owner, repo, ".github/workflows")
	if collect.IsAuthError(err) {
		return err
	}
	if err := c.enrichAdvisories(ctx, owner, repo, result); err != nil {
		return err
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
	result.Activity.ReleaseCadence90d = releaseVelocity(releases, 90*24*time.Hour)
	if len(releases) > 0 {
		result.Activity.LastRelease = releases[0].TagName
		result.Activity.LastReleasePublishedAt = &releases[0].PublishedAt
		result.Activity.LatestTagAgeDays = int(now.Sub(releases[0].PublishedAt).Hours() / 24)
	}

	result.Maintenance.ActiveMaintainers = min(3, len(contributors))
	result.Maintenance.BusFactorProxy = min(5, len(contributors))
	result.Maintenance.Archived = repoMeta.Archived
	result.Maintenance.Disabled = repoMeta.Disabled
	result.Maintenance.HasChangelog = hasChangelog
	result.Maintenance.HasRoadmap = hasRoadmap
	result.Maintenance.HasMaintainerDocs = hasMaintainerDocs

	result.Adoption.DependentsCount = repoMeta.StargazersCount / 20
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
	result.Security.Checks = append(result.Security.Checks,
		model.SecurityCheck{
			Name:    "security_policy",
			Score:   securityPolicyScore(hasSecurityPolicy),
			Status:  detectionStatus(hasSecurityPolicy),
			Details: detectionDetails("SECURITY.md", hasSecurityPolicy),
		},
		model.SecurityCheck{
			Name:    "code_of_conduct",
			Score:   communityPolicyScore(hasCodeOfConduct),
			Status:  detectionStatus(hasCodeOfConduct),
			Details: detectionDetails("CODE_OF_CONDUCT.md", hasCodeOfConduct),
		},
		model.SecurityCheck{Name: "release_hygiene", Score: scoreReleaseCheck(releases), Status: "derived"},
	)

	license := model.LicenseSignals{
		Unknown: repoMeta.License == nil || repoMeta.License.SPDXID == "" || strings.EqualFold(repoMeta.License.SPDXID, "NOASSERTION"),
	}
	if repoMeta.License != nil {
		license.SPDX = repoMeta.License.SPDXID
	}
	license.CommercialCompatible = isCommercialCompatible(license.SPDX)
	license.Copyleft = isCopyleft(license.SPDX)
	if license.Unknown {
		license.RiskNotes = append(license.RiskNotes, "license is unknown or ambiguous")
	}
	if !license.CommercialCompatible {
		license.RiskNotes = append(license.RiskNotes, "license may not be suitable for commercial use")
	}
	result.License = license

	appendEnrichmentEvidence(result, len(releases))

	return nil
}

const (
	contributorSampleWindow = "first 100 contributors"
	releaseSampleWindow     = "latest 20 releases"
)

// appendEnrichmentEvidence records provenance for every populated
// GitHub-native signal. Measured values carry their endpoint and
// sample window; derived stand-ins are flagged as proxies with the
// derivation in Method and a confidence matching how weak the
// stand-in is.
func appendEnrichmentEvidence(result *model.AnalysisResult, releaseCount int) {
	observed := result.ObservedAt
	if observed.IsZero() {
		observed = time.Now().UTC()
	}

	add := func(key, value, source, window, method string, confidence float64, proxy bool) {
		result.Evidence = append(result.Evidence, model.Evidence{
			Type:         "github",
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

	add("stars", fmt.Sprintf("%d", result.Activity.Stars), "github/repos", "", "", 1, false)
	add("forks", fmt.Sprintf("%d", result.Activity.Forks), "github/repos", "", "", 1, false)
	add("watchers", fmt.Sprintf("%d", result.Activity.Watchers), "github/repos", "", "", 1, false)
	add("contributors", fmt.Sprintf("%d", result.Community.Contributors), "github/contributors", contributorSampleWindow, "", 0.95, false)

	if result.Maintenance.ActiveMaintainers > 0 {
		add("active_maintainers", fmt.Sprintf("%d", result.Maintenance.ActiveMaintainers), "github/contributors", contributorSampleWindow,
			"min(3, contributor count); maintainer roles not sampled", 0.4, true)
	}
	if result.Maintenance.BusFactorProxy > 0 {
		add("bus_factor_proxy", fmt.Sprintf("%d", result.Maintenance.BusFactorProxy), "github/contributors", contributorSampleWindow,
			"min(5, contributor count); commit distribution not sampled", 0.4, true)
	}
	if result.Adoption.DependentsCount > 0 {
		add("dependents_count", fmt.Sprintf("%d", result.Adoption.DependentsCount), "github/repos", "",
			"stars/20 estimate; dependents not sampled", 0.3, true)
	}
	if result.Adoption.DocsHealthy {
		add("docs_healthy", "true", "github/repos", "",
			"homepage URL present; docs content not sampled", 0.4, true)
	}

	if releaseCount > 0 {
		add("last_release", result.Activity.LastRelease, "github/releases", releaseSampleWindow, "", 0.95, false)
		add("release_cadence_90d", fmt.Sprintf("%g", result.Activity.ReleaseCadence90d), "github/releases", releaseSampleWindow, "", 0.9, false)
	}
	if result.Security.HasSignedReleases {
		add("has_signed_releases", "true", "github/releases", releaseSampleWindow,
			"releases exist; signatures not verified", 0.2, true)
	}
	if result.Security.HasSAST {
		add("has_sast", "true", "github/contents", "",
			"workflow filename match; workflow content not sampled", 0.6, true)
	}
	if result.Security.HasFuzzing {
		add("has_fuzzing", "true", "github/contents", "",
			"workflow filename match; workflow content not sampled", 0.6, true)
	}

	if result.Maintenance.HasChangelog {
		add("has_changelog", "detected", "github/contents", "", "", 0.9, false)
	}
	if result.Maintenance.HasRoadmap {
		add("has_roadmap", "detected", "github/contents", "", "", 0.9, false)
	}
	if result.Maintenance.HasMaintainerDocs {
		add("has_maintainer_docs", "detected", "github/contents", "", "", 0.9, false)
	}
	if result.Community.HasCodeOfConduct {
		add("code_of_conduct", "detected", "github/contents", "", "", 0.95, false)
	}
	if result.Community.HasSecurityPolicy {
		add("security_policy", "detected", "github/contents", "", "", 0.95, false)
	}
	if !result.License.Unknown && result.License.SPDX != "" {
		add("license_spdx", result.License.SPDX, "github/repos", "", "", 1, false)
	}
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
	if authErr := collect.AuthFromResponse(resp, url, "github", c.token != ""); authErr != nil {
		return authErr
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
