package github

import (
	"testing"
	"time"
)

func TestFilterOpenPRsUsesState(t *testing.T) {
	now := time.Now()
	prs := []pullResponse{
		{State: "open", CreatedAt: now},
		{State: "closed", CreatedAt: now},
		{State: "closed", CreatedAt: now, MergedAt: &now},
	}

	if got := len(filterOpenPRs(prs)); got != 1 {
		t.Fatalf("expected 1 open PR, got %d", got)
	}
}

func TestVisibleIssuesExcludesPullRequests(t *testing.T) {
	issues := []issueResponse{
		{State: "open"},
		{State: "open", PullRequest: &struct{}{}},
	}

	if got := len(visibleIssues(issues)); got != 1 {
		t.Fatalf("expected 1 issue, got %d", got)
	}
}

func TestHasRepoFileChecksMultipleGroups(t *testing.T) {
	root := []contentResponse{{Name: "README.md", Type: "file"}}
	github := []contentResponse{{Name: "SECURITY.md", Type: "file"}}

	if !hasRepoFile([]string{"security.md"}, root, github) {
		t.Fatal("expected SECURITY.md to be detected")
	}
}
