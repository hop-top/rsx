package util

import (
	"fmt"
	"net/url"
	"strings"
)

func NormalizeRepo(input string) (owner, repo, fullURL string, err error) {
	input = strings.TrimSpace(input)
	input = strings.TrimSuffix(input, ".git")
	if strings.HasPrefix(input, "https://") || strings.HasPrefix(input, "http://") {
		u, parseErr := url.Parse(input)
		if parseErr != nil {
			return "", "", "", parseErr
		}
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(parts) < 2 {
			return "", "", "", fmt.Errorf("expected github.com/owner/repo")
		}
		owner, repo = parts[0], parts[1]
	} else {
		parts := strings.Split(strings.Trim(input, "/"), "/")
		// Go module paths arrive host-prefixed (github.com/owner/repo).
		// Only GitHub can be analyzed, so other hosts are rejected
		// rather than misread as a GitHub owner/repo.
		if len(parts) == 3 && strings.Contains(parts[0], ".") {
			if parts[0] != "github.com" {
				return "", "", "", fmt.Errorf("unsupported host %q: only github.com repositories can be analyzed", parts[0])
			}
			parts = parts[1:]
		}
		if len(parts) != 2 {
			return "", "", "", fmt.Errorf("expected owner/repo")
		}
		owner, repo = parts[0], parts[1]
	}
	fullURL = fmt.Sprintf("https://github.com/%s/%s", owner, repo)
	return owner, repo, fullURL, nil
}
