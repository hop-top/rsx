package security

import (
	"context"
	"encoding/json"
	"os/exec"
	"strings"

	"hop.top/rsx/internal/model"
)

type ScorecardCollector struct{}

func (ScorecardCollector) Collect(ctx context.Context, repoURL string) ([]model.SecurityCheck, error) {
	if _, err := exec.LookPath("scorecard"); err != nil {
		return nil, nil
	}
	cmd := exec.CommandContext(ctx, "scorecard", "--repo="+repoURL, "--format=json", "--show-details")
	out, err := cmd.Output()
	if err != nil {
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
