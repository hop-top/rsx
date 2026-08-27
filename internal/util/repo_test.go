package util

import "testing"

func TestNormalizeRepo(t *testing.T) {
	tests := []struct {
		in    string
		owner string
		repo  string
	}{
		{"owner/repo", "owner", "repo"},
		{"https://github.com/owner/repo", "owner", "repo"},
		{"https://github.com/owner/repo.git", "owner", "repo"},
		{"github.com/owner/repo", "owner", "repo"},
		{"gitlab.com/owner/repo", "owner", "repo"},
		{"https://gitlab.com/owner/repo", "owner", "repo"},
	}

	for _, tc := range tests {
		owner, repo, _, err := NormalizeRepo(tc.in)
		if err != nil {
			t.Fatalf("NormalizeRepo(%q) error = %v", tc.in, err)
		}
		if owner != tc.owner || repo != tc.repo {
			t.Fatalf("NormalizeRepo(%q) = %s/%s", tc.in, owner, repo)
		}
	}
}

func TestParseRepoTargetRoutesHosts(t *testing.T) {
	tests := []struct {
		in       string
		provider string
		host     string
		owner    string
		name     string
		url      string
	}{
		{"owner/repo", "github", "github.com", "owner", "repo", "https://github.com/owner/repo"},
		{"github.com/owner/repo", "github", "github.com", "owner", "repo", "https://github.com/owner/repo"},
		{"https://github.com/owner/repo", "github", "github.com", "owner", "repo", "https://github.com/owner/repo"},
		{"gitlab.com/owner/repo", "gitlab", "gitlab.com", "owner", "repo", "https://gitlab.com/owner/repo"},
		{"https://gitlab.com/owner/repo.git", "gitlab", "gitlab.com", "owner", "repo", "https://gitlab.com/owner/repo"},
		// GitLab sub-groups join into the owner path.
		{"gitlab.com/grp/sub/repo", "gitlab", "gitlab.com", "grp/sub", "repo", "https://gitlab.com/grp/sub/repo"},
		// Go module paths deeper than the repo root drop the extra segment.
		{"github.com/owner/repo/v2", "github", "github.com", "owner", "repo", "https://github.com/owner/repo"},
	}

	for _, tc := range tests {
		target, err := ParseRepoTarget(tc.in)
		if err != nil {
			t.Fatalf("ParseRepoTarget(%q) error = %v", tc.in, err)
		}
		if target.Provider != tc.provider || target.Host != tc.host {
			t.Fatalf("ParseRepoTarget(%q) routed to %s/%s", tc.in, target.Provider, target.Host)
		}
		if target.Owner != tc.owner || target.Name != tc.name {
			t.Fatalf("ParseRepoTarget(%q) = %s/%s", tc.in, target.Owner, target.Name)
		}
		if target.URL != tc.url {
			t.Fatalf("ParseRepoTarget(%q) URL = %s", tc.in, target.URL)
		}
	}
}

// Detection must fail closed: hosts outside the enabled provider set
// error loudly instead of being misread as one of them.
func TestParseRepoTargetRejectsUnknownHosts(t *testing.T) {
	for _, in := range []string{
		"golang.org/x/mod",
		"repo-only",
		"a/b/c",
		"bitbucket.org/owner/repo",
		"gitea.com/owner/repo",
		"gitee.com/owner/repo",
		"https://example.com/owner/repo",
		"https://bitbucket.org/owner/repo",
	} {
		if _, err := ParseRepoTarget(in); err == nil {
			t.Fatalf("ParseRepoTarget(%q) expected error, got none", in)
		}
		if _, _, _, err := NormalizeRepo(in); err == nil {
			t.Fatalf("NormalizeRepo(%q) expected error, got none", in)
		}
	}
}
