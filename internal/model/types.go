package model

import "time"

type RepoRef struct {
	Owner       string   `json:"owner"`
	Name        string   `json:"name"`
	URL         string   `json:"url"`
	Description string   `json:"description,omitempty"`
	Homepage    string   `json:"homepage,omitempty"`
	Topics      []string `json:"topics,omitempty"`
	Languages   []string `json:"languages,omitempty"`
	Private     bool     `json:"private,omitempty"`
	Archived    bool     `json:"archived,omitempty"`
	Disabled    bool     `json:"disabled,omitempty"`
}

type ScoreBreakdown struct {
	Overall            float64                  `json:"overall"`
	Categories         map[string]CategoryScore `json:"categories"`
	AppliedMultipliers map[string]float64       `json:"applied_multipliers,omitempty"`
	RawWeights         map[string]float64       `json:"raw_weights,omitempty"`
}

type CategoryScore struct {
	ID         string             `json:"id"`
	Label      string             `json:"label"`
	Score      float64            `json:"score"`
	Weight     float64            `json:"weight"`
	Multiplier float64            `json:"multiplier"`
	Reason     string             `json:"reason"`
	Metrics    map[string]float64 `json:"metrics,omitempty"`
	Notes      []string           `json:"notes,omitempty"`
}

type PolicyResult struct {
	Profile    string   `json:"profile"`
	Passed     bool     `json:"passed"`
	ExitCode   int      `json:"exit_code"`
	Vetoes     []string `json:"vetoes,omitempty"`
	Warnings   []string `json:"warnings,omitempty"`
	Thresholds []string `json:"thresholds,omitempty"`
}

type ActivitySignals struct {
	Stars                        int        `json:"stars"`
	Forks                        int        `json:"forks"`
	Watchers                     int        `json:"watchers"`
	OpenIssues                   int        `json:"open_issues"`
	OpenPRs                      int        `json:"open_prs"`
	MergedPRVelocity30d          float64    `json:"merged_pr_velocity_30d"`
	IssueResponseRate30d         float64    `json:"issue_response_rate_30d"`
	IssueCloseRate30d            float64    `json:"issue_close_rate_30d"`
	TimeToFirstResponseHours     float64    `json:"time_to_first_response_hours"`
	TimeToMergeHours             float64    `json:"time_to_merge_hours"`
	LatestAcceptedContributionAt *time.Time `json:"latest_accepted_contribution_at,omitempty"`
	LatestMaintainerActivityAt   *time.Time `json:"latest_maintainer_activity_at,omitempty"`
	CommitCadence30d             float64    `json:"commit_cadence_30d"`
	ReleaseCadence90d            float64    `json:"release_cadence_90d"`
	LastRelease                  string     `json:"last_release,omitempty"`
	LastReleasePublishedAt       *time.Time `json:"last_release_published_at,omitempty"`
	LatestTagAgeDays             int        `json:"latest_tag_age_days"`
}

type MaintenanceSignals struct {
	BusFactorProxy           int     `json:"bus_factor_proxy"`
	ContributorConcentration float64 `json:"contributor_concentration"`
	ActiveMaintainers        int     `json:"active_maintainers"`
	StaleIssues              int     `json:"stale_issues"`
	StalePRs                 int     `json:"stale_prs"`
	Archived                 bool    `json:"archived"`
	Disabled                 bool    `json:"disabled"`
	BranchProtection         string  `json:"branch_protection,omitempty"`
	HasChangelog             bool    `json:"has_changelog"`
	HasRoadmap               bool    `json:"has_roadmap"`
	HasMaintainerDocs        bool    `json:"has_maintainer_docs"`
}

type AdoptionSignals struct {
	DependentsCount     int      `json:"dependents_count"`
	PackageDownloads30d int      `json:"package_downloads_30d"`
	RegistryPackages    []string `json:"registry_packages,omitempty"`
	DocsHealthy         bool     `json:"docs_healthy"`
	NotableUsageHints   []string `json:"notable_usage_hints,omitempty"`
}

type CommunitySignals struct {
	Contributors      int      `json:"contributors"`
	DiscussionLinks   []string `json:"discussion_links,omitempty"`
	SupportLinks      []string `json:"support_links,omitempty"`
	HasCodeOfConduct  bool     `json:"has_code_of_conduct"`
	HasSecurityPolicy bool     `json:"has_security_policy"`
	Sponsors          []string `json:"sponsors,omitempty"`
	DiscordURL        string   `json:"discord_url,omitempty"`
	RedditURL         string   `json:"reddit_url,omitempty"`
	ForumURLs         []string `json:"forum_urls,omitempty"`
	ChatURLs          []string `json:"chat_urls,omitempty"`
}

type SecurityCheck struct {
	Name    string   `json:"name"`
	Score   float64  `json:"score"`
	Details []string `json:"details,omitempty"`
	Status  string   `json:"status,omitempty"`
}

type SecuritySignals struct {
	Checks                  []SecurityCheck `json:"checks,omitempty"`
	CriticalVulnerabilities int             `json:"critical_vulnerabilities"`
	HighVulnerabilities     int             `json:"high_vulnerabilities"`
	BranchProtection        string          `json:"branch_protection,omitempty"`
	TokenPermissionFindings []string        `json:"token_permission_findings,omitempty"`
	HasSAST                 bool            `json:"has_sast"`
	HasFuzzing              bool            `json:"has_fuzzing"`
	HasSignedReleases       bool            `json:"has_signed_releases"`
}

type LicenseSignals struct {
	SPDX                 string   `json:"spdx,omitempty"`
	CommercialCompatible bool     `json:"commercial_compatible"`
	Copyleft             bool     `json:"copyleft"`
	Unknown              bool     `json:"unknown"`
	RiskNotes            []string `json:"risk_notes,omitempty"`
}

type Evidence struct {
	Type       string     `json:"type"`
	Key        string     `json:"key"`
	Value      string     `json:"value"`
	Source     string     `json:"source"`
	ObservedAt *time.Time `json:"observed_at,omitempty"`
	Confidence float64    `json:"confidence"`
}

type Summary struct {
	Deterministic  string   `json:"deterministic"`
	AIEnabled      bool     `json:"ai_enabled"`
	Recommendation string   `json:"recommendation,omitempty"`
	FAQs           []string `json:"faqs,omitempty"`
}

type AnalysisResult struct {
	Repo        RepoRef            `json:"repo"`
	Scores      ScoreBreakdown     `json:"scores"`
	Policy      PolicyResult       `json:"policy"`
	Activity    ActivitySignals    `json:"activity"`
	Maintenance MaintenanceSignals `json:"maintenance"`
	Adoption    AdoptionSignals    `json:"adoption"`
	Community   CommunitySignals   `json:"community"`
	Security    SecuritySignals    `json:"security"`
	License     LicenseSignals     `json:"license"`
	Evidence    []Evidence         `json:"evidence"`
	Summary     Summary            `json:"summary"`
	ObservedAt  time.Time          `json:"observed_at"`
	Mode        string             `json:"mode"`
}

type DependencyRef struct {
	Name      string `json:"name"`
	Version   string `json:"version,omitempty"`
	Ecosystem string `json:"ecosystem"`
	Repo      string `json:"repo,omitempty"`
}

type ScanResult struct {
	Path           string           `json:"path"`
	Manifests      []string         `json:"manifests"`
	Dependencies   []DependencyRef  `json:"dependencies"`
	Unresolved     []DependencyRef  `json:"unresolved"`
	Analyses       []AnalysisResult `json:"analyses"`
	PolicyFailures []string         `json:"policy_failures,omitempty"`
	TopRisks       []string         `json:"top_risks,omitempty"`
}

type CompareResult struct {
	Profile string           `json:"profile"`
	Inputs  []string         `json:"inputs"`
	Results []AnalysisResult `json:"results"`
	Best    string           `json:"best,omitempty"`
	Worst   string           `json:"worst,omitempty"`
}
