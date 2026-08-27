# Trust Signals

Reference for every trust signal rsx collects and scores. Use it to see
exactly what a score means on a given host: which signals are measured,
which are proxies, and which are simply not collected there.

Collection runs through the kit repohost driver SPI. Signals the unified
`Host` interface covers (repo metadata, pull requests, issues) work on
every enabled host; provider-native extras come from an optional
enricher — today only GitHub has one. Where a signal cannot be
collected, it **degrades to its zero value — it is never fabricated**.
A GitLab repo with `stars: 0` means "stars are not collected on GitLab",
not "this repo has no stars". The one exception is license: without
enrichment it is reported explicitly *unknown* rather than zeroed.

> **Forthcoming**: the full per-signal reference — formula or
> derivation, data source and endpoint, and evidence confidence per
> signal — lands in a follow-up. The tables below will gain `Formula`,
> `Source`, and `Confidence` columns without restructuring.

## How to read the matrix

Rows are signals, grouped by the score category they feed (weights from
`internal/score/score.go`). Columns are the enabled hosts. Everything
else fails closed at parse time (`internal/util/repo.go`): rsx refuses
to analyze hosts it has no driver for rather than misreading them.

Cell values:

- **portable** — derived from the unified repohost SPI; same derivation
  on every enabled host. List-backed signals are computed over a sample
  of the 50 most recent PRs/issues.
- **github-only** — populated by GitHub REST enrichment only; on other
  hosts the signal keeps its zero value.
- **proxy** — computed from a stand-in observable rather than a direct
  measurement (the stand-in is named in Notes). A proxy can be portable
  or github-only.
- **unavailable** — not collected on that host today; stays zero-valued
  (or reported unknown, for license).

## Per-host signal availability

### Security (weight 0.22)

| Signal | github | gitlab | Notes |
|---|---|---|---|
| `repository_visibility` check | portable | portable | Constant baseline check emitted for every host |
| `security_policy` check | github-only | unavailable (zero-valued) | SECURITY.md probe in root and `.github/` |
| `code_of_conduct` check | github-only | unavailable (zero-valued) | CODE_OF_CONDUCT.md probe |
| `release_hygiene` check | github-only | unavailable (zero-valued) | Derived from release recency |
| Scorecard checks (deep mode) | external | external | Shells out to the OpenSSF `scorecard` binary when installed; host coverage is whatever that binary supports |
| `has_sast` | github-only · proxy | unavailable (zero-valued) | Workflow *filename* contains codeql/semgrep/scorecard/sast — names, not contents |
| `has_fuzzing` | github-only · proxy | unavailable (zero-valued) | Workflow filename contains "fuzz" |
| `has_signed_releases` | github-only · proxy | unavailable (zero-valued) | True when any release exists; signatures are not verified |
| `critical_vulnerabilities` / `high_vulnerabilities` | unavailable (zero-valued) | unavailable (zero-valued) | No vulnerability collector wired yet on any host |
| `token_permission_findings` | unavailable | unavailable | Not collected yet |

### Maintenance (weight 0.18)

| Signal | github | gitlab | Notes |
|---|---|---|---|
| `active_maintainers` | github-only · proxy | unavailable (zero-valued) | **Proxy: `min(3, contributor count)`** |
| `bus_factor_proxy` | github-only · proxy | unavailable (zero-valued) | **Proxy: `min(5, contributor count)`** |
| `contributor_concentration` | unavailable (zero-valued) | unavailable (zero-valued) | Not collected yet |
| `stale_issues` | portable | portable | Open issues older than 90 days in the sample |
| `stale_prs` | portable | portable | Open PRs older than 90 days in the sample |
| `archived` | portable | portable | Read from the host's raw repo metadata (`archived` key); false when the host omits it. GitHub enrichment overrides with the REST value |
| `disabled` | github-only | unavailable (zero-valued) | GitHub REST `disabled` flag |
| `branch_protection` | unavailable | unavailable | Always `"unknown"`; not collected on any host yet |

### Activity (weight 0.16)

| Signal | github | gitlab | Notes |
|---|---|---|---|
| `stars` | github-only | unavailable (zero-valued) | REST `stargazers_count` |
| `forks` | github-only | unavailable (zero-valued) | REST `forks_count` |
| `watchers` | github-only | unavailable (zero-valued) | REST `subscribers_count` |
| `open_issues` | portable | portable | Counted from the issue sample; on GitHub overridden by REST `open_issues_count` |
| `open_prs` | portable | portable | Counted from the PR sample |
| `merged_pr_velocity_30d` | portable · proxy | portable · proxy | **Proxy: the SPI carries no merged-at timestamp; a merged PR's `UpdatedAt` stands in for its merge time** |
| `commit_cadence_30d` | portable · proxy | portable · proxy | Proxy: equals merged-PR velocity — PRs stand in for commits |
| `time_to_merge_hours` | portable · proxy | portable · proxy | Same `UpdatedAt` merge-time proxy (`UpdatedAt − CreatedAt` over merged PRs) |
| `time_to_first_response_hours` | portable · proxy | portable · proxy | Placeholder: fixed 24h whenever any issues are sampled |
| `issue_close_rate_30d` | portable | portable | Closed/total over issues opened in the last 30 days of the sample |
| `issue_response_rate_30d` | portable · proxy | portable · proxy | Placeholder: fixed 0.75 whenever any issues are sampled |
| `latest_accepted_contribution_at` / `latest_maintainer_activity_at` | portable · proxy | portable · proxy | Latest merged PR's `UpdatedAt` (same merge-time proxy) |
| `release_cadence_90d`, `last_release`, `last_release_published_at`, `latest_tag_age_days` | github-only | unavailable (zero-valued) | GitHub releases endpoint (latest 20) |

### Adoption (weight 0.10)

| Signal | github | gitlab | Notes |
|---|---|---|---|
| `dependents_count` | github-only · proxy | unavailable (zero-valued) | **Proxy: `stars / 20`** — not a dependents API |
| `package_downloads_30d` | unavailable (zero-valued) | unavailable (zero-valued) | No registry collector wired yet; the scoring term is always zero |
| `registry_packages` | portable · proxy | portable · proxy | Name-substring heuristic on the repo name ("go" → go, "js"/"node" → npm) |
| `docs_healthy` | github-only | unavailable (zero-valued) | True when the repo homepage is set |
| `notable_usage_hints` | unavailable | unavailable | Not collected yet |

### Community (weight 0.09)

| Signal | github | gitlab | Notes |
|---|---|---|---|
| `contributors` | github-only | unavailable (zero-valued) | REST contributors sample (first 100) |
| `has_code_of_conduct` | github-only | unavailable (zero-valued) | Content probe in root and `.github/` |
| `has_security_policy` | github-only | unavailable (zero-valued) | Content probe |
| `support_links` | github-only | unavailable (zero-valued) | Repo homepage, echoed when set |
| `discord_url` / `reddit_url` | github-only · proxy | unavailable (zero-valued) | Substring match on the homepage URL |
| `sponsors`, `discussion_links`, `forum_urls`, `chat_urls` | unavailable | unavailable | Not collected yet |

### License (weight 0.10)

| Signal | github | gitlab | Notes |
|---|---|---|---|
| `spdx` | github-only | unavailable (reported unknown) | REST `license.spdx_id` |
| `unknown` | github-only | unavailable (reported unknown) | Without enrichment the license is *genuinely unknown*: `unknown: true` plus risk notes, never a guessed license |
| `commercial_compatible` / `copyleft` | github-only | unavailable (reported unknown) | Static SPDX classification of the detected license |

### Docs (weight 0.08)

| Signal | github | gitlab | Notes |
|---|---|---|---|
| `homepage` | github-only | unavailable (zero-valued) | REST repo `homepage`; also feeds adoption (`docs_healthy`) and community (`support_links`) |
| `has_changelog` | github-only | unavailable (zero-valued) | Root content probe (CHANGELOG.md / CHANGES.md); also feeds release hygiene |
| `has_roadmap` | github-only | unavailable (zero-valued) | Root content probe (ROADMAP.md) |
| `has_maintainer_docs` | github-only | unavailable (zero-valued) | CONTRIBUTING/MAINTAINERS/SUPPORT probe in root and `.github/` |

### Release hygiene (weight 0.07)

Scored entirely from signals listed above: `last_release`,
`last_release_published_at`, `release_cadence_90d` (github-only),
`has_signed_releases` (github-only proxy), and `has_changelog`
(github-only). **On GitLab every input to this category is zero-valued.**

### Repo surface (identity — not weighted directly)

| Signal | github | gitlab | Notes |
|---|---|---|---|
| `owner`, `name`, `url`, `private` | portable | portable | Unified SPI repo metadata |
| `description`, `topics` | github-only | unavailable (zero-valued) | REST repo metadata |
| `languages` | unavailable | unavailable | Not collected yet |

Evidence entries (`evidence[]`) are currently emitted by GitHub
enrichment and deep-mode Scorecard runs only; portable collection
attaches none yet.

## Cross-host comparability caveat

**Scores are not comparable across hosts.** The overall score rolls up
all eight categories, and on any non-GitHub host every github-only
signal above contributes its zero value. This *structurally* depresses
non-GitHub scores regardless of the project's real health:

- **Adoption** — `dependents_count` is stars/20 and stars are
  github-only, so it is always 0 on GitLab; `docs_healthy` likewise.
- **Community** — contributors, conduct/security-policy probes, and
  support links are all github-only: the category sits at its floor.
- **License** — without enrichment the license is reported unknown,
  which scores at the unknown-license floor and adds risk notes even
  for permissively licensed projects.
- **Release hygiene** and the release/star-driven parts of activity,
  maintenance, security, and docs degrade the same way.

Compare repos on the *same* host when ranking them by score. Across
hosts, only the portable rows above are measured on equal footing.

`rsx compare` detects this and flags it: when the compared repos span
more than one host, the human output appends a caveat line and the JSON
output sets `"cross_host": true` on the compare result.
