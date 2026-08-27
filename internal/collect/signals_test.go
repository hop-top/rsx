package collect

import (
	"testing"
	"time"

	"hop.top/kit/go/integrations/repohost"
)

func TestCountOpenPRsUsesState(t *testing.T) {
	now := time.Now()
	prs := []repohost.PullRequest{
		{State: "open", CreatedAt: now},
		{State: "closed", CreatedAt: now},
		{State: "merged", CreatedAt: now, UpdatedAt: now},
	}

	if got := countOpenPRs(prs); got != 1 {
		t.Fatalf("expected 1 open PR, got %d", got)
	}
}

func TestMergedPRVelocityCountsRecentMerges(t *testing.T) {
	now := time.Now()
	prs := []repohost.PullRequest{
		{State: "merged", CreatedAt: now.Add(-48 * time.Hour), UpdatedAt: now.Add(-24 * time.Hour)},
		{State: "merged", CreatedAt: now.Add(-100 * 24 * time.Hour), UpdatedAt: now.Add(-90 * 24 * time.Hour)},
		{State: "closed", CreatedAt: now.Add(-24 * time.Hour), UpdatedAt: now.Add(-time.Hour)},
	}

	if got := mergedPRVelocity(prs, 30*24*time.Hour); got != 1 {
		t.Fatalf("expected velocity 1, got %v", got)
	}
}

func TestAvgMergeTimeOnlyMergedPRs(t *testing.T) {
	now := time.Now()
	prs := []repohost.PullRequest{
		{State: "merged", CreatedAt: now.Add(-10 * time.Hour), UpdatedAt: now},
		{State: "open", CreatedAt: now.Add(-100 * time.Hour)},
	}

	if got := avgMergeTime(prs); got < 9.9 || got > 10.1 {
		t.Fatalf("expected ~10h merge time, got %v", got)
	}
}

func TestLatestMergedPRPicksNewest(t *testing.T) {
	now := time.Now()
	older := now.Add(-48 * time.Hour)
	prs := []repohost.PullRequest{
		{State: "merged", UpdatedAt: older},
		{State: "merged", UpdatedAt: now},
		{State: "closed", UpdatedAt: now.Add(time.Hour)},
	}

	got := latestMergedPR(prs)
	if got == nil || !got.Equal(now) {
		t.Fatalf("expected latest merged %v, got %v", now, got)
	}
}

func TestStaleCountsUseCreatedAt(t *testing.T) {
	now := time.Now()
	old := now.Add(-100 * 24 * time.Hour)
	prs := []repohost.PullRequest{
		{State: "open", CreatedAt: old},
		{State: "open", CreatedAt: now},
		{State: "closed", CreatedAt: old},
	}
	issues := []repohost.Issue{
		{State: "open", CreatedAt: old},
		{State: "closed", CreatedAt: old},
		{State: "open", CreatedAt: now},
	}

	if got := countStalePRs(prs, 90*24*time.Hour); got != 1 {
		t.Fatalf("expected 1 stale PR, got %d", got)
	}
	if got := countStaleIssues(issues, 90*24*time.Hour); got != 1 {
		t.Fatalf("expected 1 stale issue, got %d", got)
	}
}

func TestIssueCloseRateWithinWindow(t *testing.T) {
	now := time.Now()
	issues := []repohost.Issue{
		{State: "closed", CreatedAt: now.Add(-24 * time.Hour)},
		{State: "open", CreatedAt: now.Add(-24 * time.Hour)},
		{State: "closed", CreatedAt: now.Add(-100 * 24 * time.Hour)},
	}

	if got := issueCloseRate(issues, 30*24*time.Hour); got != 0.5 {
		t.Fatalf("expected close rate 0.5, got %v", got)
	}
}
