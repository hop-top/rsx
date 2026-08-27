package github

import (
	"context"
	"fmt"
	"strings"
	"time"

	"hop.top/rsx/internal/collect"
	"hop.top/rsx/internal/model"
)

// advisoryResponse is one repository security advisory from
// GET /repos/{owner}/{repo}/security-advisories. The endpoint serves
// published advisories for public repositories without a token.
type advisoryResponse struct {
	GHSAID      string     `json:"ghsa_id"`
	Severity    string     `json:"severity"`
	State       string     `json:"state"`
	WithdrawnAt *time.Time `json:"withdrawn_at"`
}

func (c *Client) fetchAdvisories(ctx context.Context, owner, repo string) ([]advisoryResponse, error) {
	var out []advisoryResponse
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/security-advisories?per_page=100", owner, repo)
	if err := c.get(ctx, url, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// enrichAdvisories populates the vulnerability counts from published
// repository security advisories — one request, cheap enough for
// every analysis mode. Auth rejections propagate (systemic, like the
// other sub-fetches); any other failure keeps the counts at zero and
// records the advisory evidence as unavailable, so a failed fetch is
// never mistaken for a measured clean result.
func (c *Client) enrichAdvisories(ctx context.Context, owner, repo string, result *model.AnalysisResult) error {
	advisories, err := c.fetchAdvisories(ctx, owner, repo)
	if collect.IsAuthError(err) {
		return err
	}
	if err != nil {
		observed := result.ObservedAt
		result.Evidence = append(result.Evidence, model.Evidence{
			Type:       "github",
			Key:        collect.AdvisoryEvidenceKey,
			Value:      "unavailable",
			Source:     "github/security-advisories",
			Method:     "advisory fetch failed; counts not measured",
			Confidence: 0,
			ObservedAt: &observed,
		})
		return nil
	}

	var critical, high int
	for _, advisory := range advisories {
		if advisory.WithdrawnAt != nil {
			continue
		}
		switch strings.ToLower(advisory.Severity) {
		case "critical":
			critical++
		case "high":
			high++
		}
	}
	result.Security.CriticalVulnerabilities = critical
	result.Security.HighVulnerabilities = high
	observed := result.ObservedAt
	result.Evidence = append(result.Evidence, model.Evidence{
		Type:       "github",
		Key:        collect.AdvisoryEvidenceKey,
		Value:      fmt.Sprintf("checked: %d critical, %d high", critical, high),
		Source:     "github/security-advisories",
		Method:     "published, non-withdrawn repository advisories counted by severity",
		Confidence: 0.9,
		ObservedAt: &observed,
	})
	return nil
}
