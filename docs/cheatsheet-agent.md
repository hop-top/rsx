# rsx Cheatsheet — Dependency Vetting (Agent)

Quick reference for autonomous agents, scripts, and LLMs using rsx.
Scannable in 30 seconds.

---

## Prerequisites

```bash
PATH=/opt/homebrew/bin:$HOME/.local/bin:$PATH rsx version   # verify binary
```

---

## Agent Rule

**NEVER add a dependency without running `rsx analyze` first.**
Block on risky results. Use `compare` when choosing between candidates.

---

## Core Commands

```bash
# Analyze a repo (quick by default)
rsx analyze <owner/repo>
rsx analyze <github-url>
rsx analyze <owner/repo> --mode deep        # deeper signal collection
rsx analyze <owner/repo> --format json      # machine-readable (or yaml)
rsx analyze <owner/repo> --markdown         # markdown report
rsx analyze <owner/repo> --refresh          # bypass cache

# Analyze multiple repos at once
rsx analyze <owner/repo1> <owner/repo2>
rsx analyze <owner/repo1> <owner/repo2> --details   # full per-repo report

# Audit local manifest(s)
rsx audit [path]                            # reads package.json, go.mod, etc.
rsx audit [path] --format json

# Compare candidates side by side
rsx compare <owner/repo1> <owner/repo2>
rsx compare <owner/repo1> <owner/repo2> <owner/repo3>

# Explain pass/fail rationale
rsx explain <owner/repo>

# Policy gate (CI / automated checks)
rsx policy test <owner/repo>
rsx policy test <path>                      # run against local manifest path
rsx policy test <owner/repo> --policy-profile strict-security
```

---

## Policy Profiles

| Profile | When to use |
|---------|-------------|
| `balanced` (default) | general-purpose vetting |
| `commercial` | license-sensitive / production products |
| `strict-security` | security-critical paths |

```bash
rsx analyze <owner/repo> --policy-profile commercial
rsx analyze <owner/repo> --policy-profile strict-security
```

---

## Score Categories

| Category | Covers |
|----------|--------|
| `security` | vuln evidence, security posture |
| `maintenance` | issue/PR responsiveness, staleness |
| `activity` | commit cadence, recency |
| `adoption` | stars, dependents, downloads |
| `community` | contributors, governance |
| `docs` | readme, changelog, examples |
| `license` | SPDX identifier, commerciability |
| `release_hygiene` | tag cadence, changelog discipline |

Scores: `0..10` normalized. Overall = weighted average.
Vetoes and multipliers applied after evidence collection.

---

## Output Fields (`--format json`)

`AnalysisResult`: `repo`, `scores`, `policy`, `activity`, `maintenance`,
`adoption`, `community`, `security`, `license`, `evidence`, `summary`

`ScanResult` (audit): `path`, `manifests`, `dependencies`, `unresolved`,
`analyses`, `policy_failures`

---

## Analysis Modes

| Mode | Use |
|------|-----|
| `quick` (default) | sufficient for most vetting; fast |
| `deep` | full signal collection; use for critical deps |

---

## Decision Matrix

| Result | Action |
|--------|--------|
| Pass, score ≥ 7 | proceed |
| Pass, score 4–7 | proceed with caution; note risk |
| Fail or score < 4 | block; find alternative or `compare` |
| Policy failure | block unconditionally |

---

## Error Handling

| Condition | Handling |
|-----------|----------|
| Rate-limited | add `--refresh` later; cache may be stale |
| Unresolved dep in audit | check `unresolved` field; may need `--refresh` |
| GitHub URL not recognized | use `owner/repo` shorthand instead |
| Binary missing | ensure `~/.local/bin` is in `PATH` |
