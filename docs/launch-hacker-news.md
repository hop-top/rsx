# RSX Hacker News Launch Pack

This document turns the RSX Hacker News plan into ready-to-post copy and a
simple runbook for a `Show HN` launch.

## Launch Goal

- Get RSX in front of technical users who evaluate OSS dependencies regularly.
- Drive high-signal feedback on the scoring model and policy workflow.
- Convert attention into repo visits, installs, issues, and stars.

## Core Positioning

Primary angle:

`RSX helps developers make dependency adoption decisions more explicit by scoring GitHub repos before they become part of the stack.`

Message pillars:

- Dependency evaluation is usually manual and inconsistent.
- Stars and recent commits are not enough to make a confident call.
- RSX makes repo tradeoffs visible across maintenance, activity, security,
  license clarity, release hygiene, docs, and policy fit.
- The tool is for triage and comparison, not as an oracle.

Avoid:

- startup or growth language
- generic "AI tool" framing
- enterprise compliance messaging
- overselling security claims
- hiding limitations or uncertainty

## Canonical Links

- GitHub: <https://github.com/hop-top/rsx>
- Install: `go install hop.top/rsx/cmd/rsx@latest`
- Scoring docs: `docs/scoring.md`
- Policy docs: `docs/policies.md`

## Launch Assets

- HN submission title
- First comment ready to paste immediately after posting
- README with a short `Why I built this` section near the top
- One or two concrete example outputs to reference in replies
- Links to scoring and policy docs

## Recommended Demo Commands

Use these commands for launch prep and HN replies:

```bash
rsx analyze charmbracelet/bubbletea
rsx compare charmbracelet/bubbletea spf13/cobra golang/go
rsx audit .
rsx policy test charmbracelet/bubbletea --policy strict-security
```

## Final Title

`Show HN: rsx, a CLI to score GitHub repos before you adopt a dependency`

## Submission Guidance

Preferred format:

- Submit as a link post to the GitHub repo
- Use the title above exactly
- Do not add marketing copy in the submission body

Fallback text-post copy if needed:

```text
I built rsx because I wanted a faster way to sanity-check GitHub dependencies before adopting them.

It’s a Go CLI for repo signal extraction: it scores repositories on things like maintenance, activity, security, license clarity, release hygiene, docs, and policy fit. It also supports side-by-side comparison, local dependency audits, and policy checks for CI.

A few constraints:
- it is GitHub-focused today
- some signals are heuristic when metadata is sparse
- security scoring is intentionally conservative
- AI post-processing is optional and off by default

I’d especially like feedback on the scoring model: what feels useful, what feels misleading, and which signals are missing.

Repo: <URL>
Docs: <URL>
```

## First Comment

Post this immediately after the submission appears:

```text
I built rsx after repeatedly doing the same dependency evaluation routine by hand: look at stars, skim commit history, check release cadence, inspect the license, see whether there’s a SECURITY.md, and then still feel unsure.

rsx tries to make that process more explicit and repeatable.

It’s a Go CLI that analyzes a GitHub repo and produces category scores for:
- security
- maintenance
- activity
- adoption
- community
- docs
- license
- release hygiene

It also supports a few workflows I wanted for day-to-day use:
- rsx analyze <repo> for a single repo
- rsx compare <repo> <repo> ... to compare candidates
- rsx audit . to inspect dependencies in a local project
- rsx policy test ... for CI gating with opinionated policy profiles

A few design choices / limitations:
- GitHub-only for now, to keep scope manageable
- scores are heuristic and meant for triage, not as an oracle
- security posture is scored conservatively when evidence is incomplete
- AI post-processing exists, but it’s optional and off by default

What I’d most like feedback on:
- whether the score breakdown is actually useful for dependency selection
- which signals feel overweighted or missing
- whether policy-based gating is something you’d use in CI

Repo: <URL>
Scoring docs: <URL>
Policy docs: <URL>
```

## Reply Bank

Use these as the first-pass responses for common HN objections and questions.

### 1. "This is just a dressed-up star counter"

```text
That would be a failure mode, so I’ve tried to avoid that. Stars are one signal, but the tool is more about making other signals visible in one pass: release hygiene, license clarity, maintainer activity, docs, and policy fit. The category breakdown matters more than the single overall score.
```

### 2. "You can’t reduce repo quality to one number"

```text
I agree. The single score is mainly there for triage and comparison. I don’t think one number can replace judgment. The practical goal is to surface the tradeoffs faster and make them inspectable rather than implicit.
```

### 3. "How exactly is security scored?"

```text
Conservatively, and only from evidence rsx can actually gather. If upstream security metadata is sparse, rsx avoids assuming a strong posture. I’d rather understate than overstate there. The intention is to flag confidence level, not to certify a repo as secure.
```

### 4. "Heuristics like this create false confidence"

```text
That’s a valid concern, and I’m treating rsx as a triage tool rather than a trust oracle. The place where it’s most useful is narrowing candidates or making policy checks explicit, not making final decisions automatically.
```

### 5. "Why GitHub-only?"

```text
Mostly scope discipline. I wanted to build something useful for the most common OSS evaluation path first, instead of trying to support every forge and ending up with a vague model everywhere. If the core model is useful, expanding sources becomes more interesting.
```

### 6. "Why not use OpenSSF Scorecard, deps.dev, or osv.dev?"

```text
Those are good tools and data sources. My goal here is a local CLI workflow for adoption decisions: analyze, compare, audit local manifests, and run policy checks in CI. I see rsx as complementary rather than a replacement for those sources.
```

### 7. "What’s the actual use case for policy gating?"

```text
Mainly teams that want a minimum bar before adding a dependency. For example, requiring a clear license, some recent maintenance activity, or a minimum score in specific categories. I wanted something more explicit than “we’ll know it when we see it.”
```

### 8. "Repo metadata is noisy, so the output will be noisy too"

```text
Yes, definitely. That’s one reason I’ve kept the README and docs explicit about limitations. A repo with sparse metadata is hard to evaluate, and rsx reflects that uncertainty instead of filling in the blanks optimistically.
```

### 9. "Does this work for internal or private repos?"

```text
If GitHub access allows it, yes in principle, especially with a token for higher API limits and private access where permitted. The current focus is still on public dependency evaluation, but private repos are part of the same general workflow.
```

### 10. "What would make this better?"

```text
The biggest improvements would probably be better signal quality and better explanations: clearer weighting, better evidence reporting, and more examples where the tool agrees or disagrees with human judgment. If people share repos where rsx gets it wrong, that’s probably the most useful input I could get.
```

## Launch Day Runbook

### T-24h

- Add a short `Why I built this` section to the README
- Add one concrete comparison example to the README or docs
- Confirm install and example commands work from a clean shell
- Pre-open GitHub repo, scoring docs, and policy docs in separate tabs

### T-2h

- Re-read the title and first comment for hype or vague claims
- Confirm you can reply live for at least 4 to 6 hours
- Prepare the first comment and 10 replies in a paste-ready note

### T+0

- Submit the link post on Hacker News
- Paste the first comment immediately
- Watch for the first wave of questions on scoring methodology and examples

### T+30m

- Reply to every substantive comment
- If one confusion repeats, tighten the README or top comment wording

### T+2h

- Collect repeated objections and feature requests
- Make small doc clarifications if needed
- Stay factual and non-defensive

### T+24h

- Review the thread for repeated patterns
- Turn strong feedback into README, docs, or issue updates
- Save standout comments for future launch collateral

## Success Signals

- Technical comments that engage with the scoring model
- Developers trying RSX on real repos and reporting back
- Issues or discussions opened with concrete feedback
- Installs and stars from relevant users, not generic traffic

## Risks

- The post reads like a startup launch instead of a maker launch
- The score feels arbitrary because examples are missing
- Optional AI support distracts from the core utility
- Replies become defensive instead of clarifying tradeoffs
- The repo page does not immediately explain the tool to HN traffic
