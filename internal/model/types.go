package model

import "time"

type RepoRef struct {
	Owner       string   `json:"owner" table:"Owner,priority=9"`
	Name        string   `json:"name" table:"Name,priority=9"`
	URL         string   `json:"url" table:"URL,priority=5"`
	Description string   `json:"description,omitempty" table:"Description,priority=2"`
	Homepage    string   `json:"homepage,omitempty"`
	Topics      []string `json:"topics,omitempty"`
	Languages   []string `json:"languages,omitempty"`
	Private     bool     `json:"private,omitempty"`
	Archived    bool     `json:"archived,omitempty"`
	Disabled    bool     `json:"disabled,omitempty"`
}

type ScoreBreakdown struct {
	Overall            float64                  `json:"overall" table:"Score,priority=8"`
	Categories         map[string]CategoryScore `json:"categories"`
	AppliedMultipliers map[string]float64       `json:"applied_multipliers,omitempty"`
	RawWeights         map[string]float64       `json:"raw_weights,omitempty"`
}

type CategoryScore struct {
	ID         string             `json:"id" table:"ID,priority=5"`
	Label      string             `json:"label" table:"Category,priority=9"`
	Score      float64            `json:"score" table:"Score,priority=8"`
	Weight     float64            `json:"weight" table:"Weight,priority=4"`
	Multiplier float64            `json:"multiplier" table:"Mult,priority=4"`
	Reason     string             `json:"reason" table:"Reason,priority=7"`
	Metrics    map[string]float64 `json:"metrics,omitempty"`
	Notes      []string           `json:"notes,omitempty"`
}

type PolicyResult struct {
	Profile    string   `json:"profile" table:"Policy,priority=7"`
	Passed     bool     `json:"passed" table:"Passed,priority=9"`
	ExitCode   int      `json:"exit_code"`
	Vetoes     []string `json:"vetoes,omitempty"`
	Warnings   []string `json:"warnings,omitempty"`
	Thresholds []string `json:"thresholds,omitempty"`
}

// ActivitySignals carries measured activity data only. Signals that
// would need comment timelines the collectors do not fetch (time to
// first response, issue response rate) are deliberately absent:
// zero-valued-or-absent beats fabricated.
type ActivitySignals struct {
	Stars                        int        `json:"stars" table:"Stars,priority=5"`
	Forks                        int        `json:"forks" table:"Forks,priority=4"`
	Watchers                     int        `json:"watchers" table:"Watchers,priority=3"`
	OpenIssues                   int        `json:"open_issues" table:"Issues,priority=5"`
	OpenPRs                      int        `json:"open_prs" table:"PRs,priority=5"`
	MergedPRVelocity30d          float64    `json:"merged_pr_velocity_30d"`
	IssueCloseRate30d            float64    `json:"issue_close_rate_30d"`
	TimeToMergeHours             float64    `json:"time_to_merge_hours"`
	LatestAcceptedContributionAt *time.Time `json:"latest_accepted_contribution_at,omitempty"`
	LatestMaintainerActivityAt   *time.Time `json:"latest_maintainer_activity_at,omitempty"`
	CommitCadence30d             float64    `json:"commit_cadence_30d"`
	ReleaseCadence90d            float64    `json:"release_cadence_90d"`
	LastRelease                  string     `json:"last_release,omitempty" table:"Release,priority=6"`
	LastReleasePublishedAt       *time.Time `json:"last_release_published_at,omitempty"`
	LatestTagAgeDays             int        `json:"latest_tag_age_days"`
}

type MaintenanceSignals struct {
	BusFactorProxy           int     `json:"bus_factor_proxy" table:"BusFactor,priority=5"`
	ContributorConcentration float64 `json:"contributor_concentration"`
	ActiveMaintainers        int     `json:"active_maintainers" table:"Maintainers,priority=5"`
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
	DependentsCount     int      `json:"dependents_count" table:"Dependents,priority=4"`
	PackageDownloads30d int      `json:"package_downloads_30d" table:"Downloads,priority=5"`
	DocsHealthy         bool     `json:"docs_healthy" table:"Docs,priority=3"`
	NotableUsageHints   []string `json:"notable_usage_hints,omitempty"`
}

type CommunitySignals struct {
	Contributors      int      `json:"contributors" table:"Contributors,priority=5"`
	DiscussionLinks   []string `json:"discussion_links,omitempty"`
	SupportLinks      []string `json:"support_links,omitempty"`
	HasCodeOfConduct  bool     `json:"has_code_of_conduct" table:"CoC,priority=3"`
	HasSecurityPolicy bool     `json:"has_security_policy" table:"SecPolicy,priority=4"`
	Sponsors          []string `json:"sponsors,omitempty"`
	DiscordURL        string   `json:"discord_url,omitempty"`
	RedditURL         string   `json:"reddit_url,omitempty"`
	ForumURLs         []string `json:"forum_urls,omitempty"`
	ChatURLs          []string `json:"chat_urls,omitempty"`
}

type SecurityCheck struct {
	Name    string   `json:"name" table:"Check,priority=9"`
	Score   float64  `json:"score" table:"Score,priority=8"`
	Details []string `json:"details,omitempty"`
	Status  string   `json:"status,omitempty" table:"Status,priority=7"`
}

type SecuritySignals struct {
	Checks                  []SecurityCheck `json:"checks,omitempty"`
	CriticalVulnerabilities int             `json:"critical_vulnerabilities" table:"CritVuls,priority=9"`
	HighVulnerabilities     int             `json:"high_vulnerabilities" table:"HighVuls,priority=8"`
	BranchProtection        string          `json:"branch_protection,omitempty" table:"BranchProt,priority=5"`
	TokenPermissionFindings []string        `json:"token_permission_findings,omitempty"`
	HasSAST                 bool            `json:"has_sast" table:"SAST,priority=5"`
	HasFuzzing              bool            `json:"has_fuzzing" table:"Fuzz,priority=4"`
	HasSignedReleases       bool            `json:"has_signed_releases" table:"Signed,priority=4"`
}

type LicenseSignals struct {
	SPDX                 string   `json:"spdx,omitempty" table:"License,priority=7"`
	CommercialCompatible bool     `json:"commercial_compatible" table:"CommOK,priority=6"`
	Copyleft             bool     `json:"copyleft" table:"Copyleft,priority=5"`
	Unknown              bool     `json:"unknown" table:"Unknown,priority=4"`
	RiskNotes            []string `json:"risk_notes,omitempty"`
}

// Evidence is one provenance record for a reported signal: where the
// value came from, how much of the data was sampled, and how much to
// trust it. Derived stand-ins are flagged Proxy with the derivation
// spelled out in Method and a lowered Confidence. The additions over
// the original shape (Method, SampleWindow, Proxy) are omitempty, so
// existing consumers keep decoding.
type Evidence struct {
	Type         string     `json:"type" table:"Type,priority=8"`
	Key          string     `json:"key" table:"Key,priority=7"`
	Value        string     `json:"value" table:"Value,priority=9"`
	Source       string     `json:"source" table:"Source,priority=6"`
	Method       string     `json:"method,omitempty"`
	SampleWindow string     `json:"sample_window,omitempty"`
	Proxy        bool       `json:"proxy,omitempty" table:"Proxy,priority=3"`
	ObservedAt   *time.Time `json:"observed_at,omitempty" table:"Observed,priority=5"`
	Confidence   float64    `json:"confidence" table:"Conf,priority=4"`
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
