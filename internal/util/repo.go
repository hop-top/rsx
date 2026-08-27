package util

import (
	"fmt"
	"net/url"
	"strings"

	"hop.top/kit/go/integrations/repohost"
)

// RepoTarget identifies a repository on a supported repo host.
type RepoTarget struct {
	// Provider is the repohost driver name ("github", "gitlab").
	Provider string
	// Host is the hostname, e.g. "github.com".
	Host string
	// BaseURL is the scheme://host root. Empty implies the
	// provider's SaaS default.
	BaseURL string
	// Owner is the repository owner; for GitLab sub-groups the
	// joined sub-group path (e.g. "grp/sub").
	Owner string
	// Name is the repository name.
	Name string
	// URL is the canonical web URL of the repository.
	URL string
}

// supportedProviders is the closed set of drivers rsx enables. Hosts
// resolving to any other provider fail loudly instead of being
// misread: detection fails closed, never open.
var supportedProviders = map[string]struct{}{
	"github": {},
	"gitlab": {},
}

// ParseRepoTarget resolves a repository reference to its host and
// driver. Accepted shapes: "owner/repo" (defaults to github.com),
// host-prefixed refs ("github.com/owner/repo", "gitlab.com/grp/sub/repo"),
// and full https:// URLs. Unknown hosts error loudly.
func ParseRepoTarget(input string) (RepoTarget, error) {
	in := strings.TrimSpace(input)
	in = strings.TrimSuffix(in, ".git")
	if strings.HasPrefix(in, "https://") || strings.HasPrefix(in, "http://") {
		return targetFromURL(in)
	}
	trimmed := strings.Trim(in, "/")
	parts := strings.Split(trimmed, "/")
	// Host-prefixed refs (github.com/o/r, gitlab.com/grp/sub/r) arrive
	// without a scheme; a dot in the first segment marks a host.
	if len(parts) > 1 && strings.Contains(parts[0], ".") {
		return targetFromURL("https://" + trimmed)
	}
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return RepoTarget{}, fmt.Errorf("expected owner/repo")
	}
	return RepoTarget{
		Provider: "github",
		Host:     "github.com",
		Owner:    parts[0],
		Name:     parts[1],
		URL:      "https://github.com/" + parts[0] + "/" + parts[1],
	}, nil
}

func targetFromURL(raw string) (RepoTarget, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return RepoTarget{}, err
	}
	parsed, err := repohost.ParseURL(raw)
	if err != nil {
		if knownHost(u.Host) {
			// Supported host, malformed reference (e.g. missing repo).
			return RepoTarget{}, err
		}
		return RepoTarget{}, unsupportedHostErr(u.Host)
	}
	if _, ok := supportedProviders[parsed.Provider]; !ok {
		return RepoTarget{}, unsupportedHostErr(u.Host)
	}
	if parsed.Owner == "" || parsed.Repo == "" {
		return RepoTarget{}, fmt.Errorf("expected owner/repo")
	}
	return RepoTarget{
		Provider: parsed.Provider,
		Host:     strings.ToLower(u.Host),
		BaseURL:  parsed.BaseURL,
		Owner:    parsed.Owner,
		Name:     parsed.Repo,
		URL:      parsed.BaseURL + "/" + parsed.Owner + "/" + parsed.Repo,
	}, nil
}

// knownHost reports whether host belongs to a supported provider's
// namespace, used only to pick the more precise error message.
func knownHost(host string) bool {
	h := strings.ToLower(host)
	return h == "github.com" || h == "gitlab.com" ||
		strings.HasPrefix(h, "github.") || strings.HasPrefix(h, "gitlab.")
}

func unsupportedHostErr(host string) error {
	return fmt.Errorf("unsupported host %q: only github.com and gitlab.com repositories can be analyzed", host)
}

// NormalizeRepo resolves a repository reference to owner, repo, and
// canonical URL. Kept for callers that don't need the full
// [RepoTarget]; the same host rules apply.
func NormalizeRepo(input string) (owner, repo, fullURL string, err error) {
	target, err := ParseRepoTarget(input)
	if err != nil {
		return "", "", "", err
	}
	return target.Owner, target.Name, target.URL, nil
}
