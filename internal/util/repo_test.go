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

func TestNormalizeRepoRejectsNonGitHubHosts(t *testing.T) {
	for _, in := range []string{
		"gitlab.com/owner/repo",
		"golang.org/x/mod",
		"repo-only",
		"a/b/c",
	} {
		if _, _, _, err := NormalizeRepo(in); err == nil {
			t.Fatalf("NormalizeRepo(%q) expected error, got none", in)
		}
	}
}
