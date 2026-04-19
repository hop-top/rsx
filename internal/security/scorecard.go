package security

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"time"

	"hop.top/rsx/internal/model"
)

// DefaultScorecardTimeout is the fallback when no timeout is configured.
const DefaultScorecardTimeout = 30 * time.Second

type ScorecardCollector struct {
	GitHubToken string
	Timeout     time.Duration
}

func (sc ScorecardCollector) timeout() time.Duration {
	if sc.Timeout > 0 {
		return sc.Timeout
	}
	return DefaultScorecardTimeout
}

func (sc ScorecardCollector) Collect(ctx context.Context, repoURL string) ([]model.SecurityCheck, error) {
	if _, err := exec.LookPath("scorecard"); err != nil {
		slog.Debug("scorecard not installed, skipping")
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(ctx, sc.timeout())
	defer cancel()
	cmd := exec.CommandContext(ctx, "scorecard", "--repo="+repoURL, "--format=json", "--show-details")
	cmd.WaitDelay = 2 * time.Second
	cmd.Cancel = func() error {
		return cmd.Process.Signal(os.Interrupt)
	}
	if sc.GitHubToken != "" {
		cmd.Env = filterEnv("GITHUB_TOKEN")
		cmd.Env = append(cmd.Env, "GITHUB_TOKEN="+sc.GitHubToken)
	}
	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			slog.Warn("scorecard timed out", "repo", repoURL, "timeout", sc.timeout())
		}
		return nil, err
	}
	var payload struct {
		Checks []struct {
			Name          string  `json:"name"`
			Score         float64 `json:"score"`
			Reason        string  `json:"reason"`
			Documentation struct {
				Short string `json:"short"`
			} `json:"documentation"`
			Details []string `json:"details"`
		} `json:"checks"`
	}
	if err := json.Unmarshal(out, &payload); err != nil {
		return nil, err
	}
	checks := make([]model.SecurityCheck, 0, len(payload.Checks))
	for _, check := range payload.Checks {
		status := strings.TrimSpace(check.Reason)
		if status == "" {
			status = strings.TrimSpace(check.Documentation.Short)
		}
		checks = append(checks, model.SecurityCheck{
			Name:    check.Name,
			Score:   check.Score,
			Status:  status,
			Details: check.Details,
		})
	}
	return checks, nil
}

// filterEnv returns os.Environ() without entries matching the given key.
func filterEnv(key string) []string {
	prefix := key + "="
	env := os.Environ()
	out := make([]string, 0, len(env))
	for _, e := range env {
		if !strings.HasPrefix(e, prefix) {
			out = append(out, e)
		}
	}
	return out
}
