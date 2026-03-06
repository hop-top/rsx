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
