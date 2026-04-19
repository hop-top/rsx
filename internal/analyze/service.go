package analyze

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"hop.top/kit/go/ai/llm"
	"hop.top/kit/go/runtime/bus"
	"hop.top/rsx/internal/cache"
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
	owner, repo, _, err := util.NormalizeRepo(input)
	if err != nil {
		return model.AnalysisResult{}, err
	}
	slug := owner + "/" + repo

	if refresh && s.bus != nil {
		_ = s.bus.Publish(ctx, bus.NewEvent(events.RepoCacheCleared, "rsx", slug))
	}

	if !refresh && s.cache != nil {
		if cached, ok, err := s.cache.Get(ctx, slug); err == nil && ok {
			return cached, nil
		}
	}
	result, err := s.gh.Collect(ctx, owner, repo)
	if err != nil {
		return model.AnalysisResult{}, err
	}
	result.Mode = mode
	if mode != config.ModeQuick {
		if checks, err := s.scorecard.Collect(ctx, result.Repo.URL); err == nil && len(checks) > 0 {
			result.Security.Checks = append(result.Security.Checks, checks...)
			result.Evidence = append(result.Evidence, model.Evidence{
				Type:       "scorecard",
				Key:        "checks",
				Value:      fmt.Sprintf("%d", len(checks)),
				Source:     "scorecard-cli",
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

	if s.cfg.AI.Enabled {
		result.Summary.AIEnabled = true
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
		Profile: profile,
		Inputs:  append([]string(nil), inputs...),
		Results: results,
	}
	if len(results) > 0 {
		out.Best = results[0].Repo.Owner + "/" + results[0].Repo.Name
		out.Worst = results[len(results)-1].Repo.Owner + "/" + results[len(results)-1].Repo.Name
	}
	return out, nil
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

func guessRepoFromPackage(dep model.DependencyRef) string {
	switch dep.Ecosystem {
	case "npm":
		name := strings.TrimPrefix(dep.Name, "@")
		parts := strings.Split(name, "/")
		if len(parts) == 2 {
			return parts[0] + "/" + parts[1]
		}
	case "cargo":
		return dep.Name + "/" + dep.Name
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
