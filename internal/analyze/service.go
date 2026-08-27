package analyze

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"hop.top/kit/go/ai/llm"
	"hop.top/kit/go/integrations/repohost"
	"hop.top/kit/go/runtime/bus"
	"hop.top/rsx/internal/cache"
	"hop.top/rsx/internal/collect"
	"hop.top/rsx/internal/config"
	"hop.top/rsx/internal/events"
	gh "hop.top/rsx/internal/github"
	"hop.top/rsx/internal/manifest"
	"hop.top/rsx/internal/model"
	"hop.top/rsx/internal/policy"
	"hop.top/rsx/internal/score"
	"hop.top/rsx/internal/security"
	"hop.top/rsx/internal/util"
)

type Service struct {
	cfg       config.Config
	cache     *cache.Store
	gh        *gh.Client
	bus       bus.Bus
	llm       *llm.Client
	scorecard security.ScorecardCollector
	// openHost overrides the default repohost driver factory for
	// non-GitHub targets; tests inject mock drivers here.
	openHost func(ctx context.Context, target util.RepoTarget) (repohost.Host, error)
}

func New(cfg config.Config, store *cache.Store, b bus.Bus, l *llm.Client, ghToken string) *Service {
	return &Service{
		cfg:   cfg,
		cache: store,
		gh:    gh.New(ghToken),
		bus:   b,
		llm:   l,
		scorecard: security.ScorecardCollector{
			GitHubToken: ghToken,
			Timeout:     cfg.ScorecardTimeout,
		},
	}
}

func (s *Service) Analyze(ctx context.Context, input, mode, profile string, refresh bool) (model.AnalysisResult, error) {
	target, err := util.ParseRepoTarget(input)
	if err != nil {
		return model.AnalysisResult{}, err
	}
	slug := target.Host + "/" + target.Owner + "/" + target.Name

	if refresh && s.bus != nil {
		_ = s.bus.Publish(ctx, bus.NewEvent(events.RepoCacheCleared, "rsx", slug))
	}

	if !refresh && s.cache != nil {
		if cached, ok, err := s.cache.Get(ctx, slug); err == nil && ok {
			return cached, nil
		}
	}
	result, err := s.collectTarget(ctx, target)
	if err != nil {
		return model.AnalysisResult{}, err
	}
	result.Mode = mode
	if mode != config.ModeQuick {
		if checks, err := s.scorecard.Collect(ctx, result.Repo.URL); err == nil && len(checks) > 0 {
			result.Security.Checks = append(result.Security.Checks, checks...)
			observed := result.ObservedAt
			result.Evidence = append(result.Evidence, model.Evidence{
				Type:       "scorecard",
				Key:        "checks",
				Value:      fmt.Sprintf("%d", len(checks)),
				Source:     "scorecard-cli",
				ObservedAt: &observed,
				Confidence: 0.9,
			})
		}
	}
	score.Build(&result)
	result.Policy = policy.Apply(&result, policy.BuiltIn(profile))

	if s.bus != nil {
		_ = s.bus.Publish(ctx, bus.NewEvent(events.RepoAuditDone, "rsx", result))
		if !result.Policy.Passed {
			_ = s.bus.Publish(ctx, bus.NewEvent(events.RepoAuditVetoed, "rsx", result))
		} else {
			_ = s.bus.Publish(ctx, bus.NewEvent(events.RepoAuditPassed, "rsx", result))
		}
	}

	// Recommendation and FAQs come from deterministic templates; the
	// LLM client is never invoked on this path, so the output must not
	// be labeled AI-generated. AIEnabled stays false until a model
	// call actually produces the summary.
	if s.cfg.AI.Enabled {
		result.Summary.Recommendation = buildRecommendation(result)
		if s.cfg.AI.FAQ {
			result.Summary.FAQs = []string{
				"Is this repo commercially safe to use?",
				"How active is the maintainer team?",
			}
		}
	}
	if s.cache != nil {
		_ = s.cache.Put(ctx, slug, result)
	}
	return result, nil
}

// collectTarget routes collection by provider: github.com keeps the
// enriched GitHub-native path; every other supported host goes
// through its repohost driver with portable signals only (GitHub-only
// signals stay zero-valued there — degraded, never fabricated).
func (s *Service) collectTarget(ctx context.Context, target util.RepoTarget) (model.AnalysisResult, error) {
	if target.Provider == "github" && target.Host == "github.com" {
		return s.gh.Collect(ctx, target.Owner, target.Name)
	}
	open := s.openHost
	if open == nil {
		open = openHost
	}
	host, err := open(ctx, target)
	if err != nil {
		return model.AnalysisResult{}, err
	}
	return collect.New(host, nil).Collect(ctx, target)
}

// openHost opens the repohost driver for target with auth-rejection
// classification at the transport. Tokens resolve through each
// driver's environment fallback (e.g. GITLAB_TOKEN).
func openHost(ctx context.Context, target util.RepoTarget) (repohost.Host, error) {
	hc := &http.Client{
		Timeout:   15 * time.Second,
		Transport: collect.NewAuthTransport(nil, target.Provider, hostTokenPresent(target.Provider)),
	}
	host, err := repohost.Open(ctx, repohost.Config{
		Provider:   target.Provider,
		BaseURL:    hostBaseURL(target),
		HTTPClient: hc,
	})
	if err != nil {
		return nil, fmt.Errorf("open %s host: %w", target.Provider, err)
	}
	return host, nil
}

func hostTokenPresent(provider string) bool {
	switch provider {
	case "gitlab":
		return os.Getenv("GITLAB_TOKEN") != ""
	case "github":
		return os.Getenv("GITHUB_TOKEN") != "" || os.Getenv("GH_TOKEN") != ""
	}
	return false
}

// hostBaseURL leaves BaseURL empty for SaaS defaults so drivers pick
// their canonical API endpoints; self-hosted instances pass through.
func hostBaseURL(target util.RepoTarget) string {
	switch target.Host {
	case "github.com", "gitlab.com":
		return ""
	}
	return target.BaseURL
}

func (s *Service) AnalyzeMany(ctx context.Context, inputs []string, mode, profile string, refresh bool) ([]model.AnalysisResult, error) {
	results := make([]model.AnalysisResult, 0, len(inputs))
	for _, input := range inputs {
		result, err := s.Analyze(ctx, input, mode, profile, refresh)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}
	return results, nil
}

func (s *Service) Compare(ctx context.Context, inputs []string, mode, profile string, refresh bool) (model.CompareResult, error) {
	results, err := s.AnalyzeMany(ctx, inputs, mode, profile, refresh)
	if err != nil {
		return model.CompareResult{}, err
	}
	sort.Slice(results, func(i, j int) bool {
		return results[i].Scores.Overall > results[j].Scores.Overall
	})
	out := model.CompareResult{
		Profile:   profile,
		Inputs:    append([]string(nil), inputs...),
		Results:   results,
		CrossHost: crossHost(results),
	}
	if len(results) > 0 {
		out.Best = results[0].Repo.Owner + "/" + results[0].Repo.Name
		out.Worst = results[len(results)-1].Repo.Owner + "/" + results[len(results)-1].Repo.Name
	}
	return out, nil
}

// crossHost reports whether results span more than one repo host,
// judged by the hostname of each result's canonical repo URL.
// Cross-host score comparisons are flagged because host-specific
// enrichment signals stay zero-valued on other hosts.
func crossHost(results []model.AnalysisResult) bool {
	hosts := map[string]struct{}{}
	for _, result := range results {
		u, err := url.Parse(result.Repo.URL)
		if err != nil || u.Host == "" {
			continue
		}
		hosts[strings.ToLower(u.Host)] = struct{}{}
	}
	return len(hosts) > 1
}

func (s *Service) Scan(ctx context.Context, path, mode, profile string, refresh bool) (model.ScanResult, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return model.ScanResult{}, err
	}

	if refresh && s.bus != nil {
		_ = s.bus.Publish(ctx, bus.NewEvent(events.RepoCacheCleared, "rsx", path))
	}

	manifestsFound, deps, err := manifest.Scan(path)
	if err != nil {
		return model.ScanResult{}, err
	}
	result := model.ScanResult{
		Path:         path,
		Manifests:    manifestsFound,
		Dependencies: deps,
	}
	seen := map[string]struct{}{}
	for _, dep := range deps {
		repoInput := dep.Repo
		if repoInput == "" {
			repoInput = guessRepoFromPackage(dep)
		}
		if repoInput == "" {
			result.Unresolved = append(result.Unresolved, dep)
			continue
		}
		if _, ok := seen[repoInput]; ok {
			continue
		}
		seen[repoInput] = struct{}{}
		analysis, err := s.Analyze(ctx, repoInput, mode, profile, refresh)
		if err != nil {
			// Auth rejection is systemic — every dependency fails the same
			// way, and a scan over degraded data would report misleading
			// scores. Fail the scan loudly instead.
			var authErr *gh.AuthError
			if errors.As(err, &authErr) {
				return model.ScanResult{}, err
			}
			result.Unresolved = append(result.Unresolved, dep)
			continue
		}
		result.Analyses = append(result.Analyses, analysis)
		if !analysis.Policy.Passed {
			result.PolicyFailures = append(result.PolicyFailures, fmt.Sprintf("%s failed %s", repoInput, analysis.Policy.Profile))
		}
	}
	sort.Slice(result.Analyses, func(i, j int) bool {
		return result.Analyses[i].Scores.Overall < result.Analyses[j].Scores.Overall
	})
	for _, analysis := range result.Analyses {
		if len(result.TopRisks) == 3 {
			break
		}
		if !analysis.Policy.Passed || analysis.Scores.Overall < 5 {
			result.TopRisks = append(result.TopRisks, fmt.Sprintf("%s score %.1f", analysis.Repo.URL, analysis.Scores.Overall))
		}
	}

	if s.bus != nil {
		_ = s.bus.Publish(ctx, bus.NewEvent(events.RepoAuditDone, "rsx", result))
	}

	return result, nil
}

func buildRecommendation(result model.AnalysisResult) string {
	if !result.Policy.Passed {
		return "Policy failed. Resolve vetoes or select a less risky dependency."
	}
	if result.Scores.Overall >= 7.5 {
		return "Healthy candidate for adoption with normal review."
	}
	if result.Scores.Overall >= 5 {
		return "Usable with targeted risk review."
	}
	return "High-risk candidate. Prefer alternatives unless the dependency is essential."
}

// guessRepoFromPackage guesses a host-qualified repo ref from a
// package name. npm and cargo names carry no host, so the guess
// stays a github.com heuristic; refs that already carry a host
// (e.g. go module paths) arrive through DependencyRef.Repo instead.
func guessRepoFromPackage(dep model.DependencyRef) string {
	switch dep.Ecosystem {
	case "npm":
		name := strings.TrimPrefix(dep.Name, "@")
		parts := strings.Split(name, "/")
		if len(parts) == 2 {
			return "github.com/" + parts[0] + "/" + parts[1]
		}
	case "cargo":
		return "github.com/" + dep.Name + "/" + dep.Name
	}
	return ""
}

func FreshMode(mode string) string {
	if mode == "" {
		return config.ModeQuick
	}
	return mode
}

func Expiry(ttl time.Duration, observedAt time.Time) bool {
	return time.Since(observedAt) > ttl
}
