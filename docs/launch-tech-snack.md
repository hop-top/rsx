# RSX Tech Snack Launch Pack

This document turns the RSX Skool launch plan into ready-to-post copy and a
simple runbook for Tech Snack.

## Launch Goal

- Make RSX feel immediately relevant to AI-assisted builders.
- Drive first installs and first successful runs.
- Turn useful first runs into comments, stars, and follow-up repo requests.

## Core Positioning

Primary angle:

`RSX helps vibe coders and indie builders sanity-check the repos they copy from before those dependencies become production debt.`

Message pillars:

- Move fast without importing nonsense.
- Check repo health before AI makes it part of your stack.
- Dependency due diligence for builders who ship fast.
- A fast CLI for repo signal extraction before adoption.

Avoid:

- enterprise compliance language
- generic "developer tool" framing
- leading with internal architecture
- making CI policy the hero in the first launch wave

## Canonical Links

- GitHub: <https://github.com/hop-top/rsx>
- Install: `go install hop.top/rsx/cmd/rsx@latest`

## Launch Assets

- One short terminal demo GIF or screen recording
- One static screenshot of `rsx analyze`
- One static screenshot of `rsx compare`
- One simple image for `analyze -> compare -> audit -> policy test`
- One pinned comment with install command and repo link

## Recommended Demo Commands

Use these commands for launch content and comment replies:

```bash
rsx analyze openai/openai-agents-js
rsx compare vercel/ai openai/openai-agents-js crewAIInc/crewAI
rsx audit .
rsx policy test openai/openai-agents-js --policy strict-security
```

Sample output anchors taken from local verification:

```text
openai/openai-agents-js
PASS  score 7.1/10  mode quick  policy balanced
Overall score 7.1/10. Activity 6.7, maintenance 10.0, security 5.9, and license 10.0 are the main decision signals.
Usable with targeted risk review.
```

```text
Comparison
repo                           score  security   activity   maint      license
openai/openai-agents-js        7.1    5.9        6.7        10.0       10.0
crewAIInc/crewAI               7.0    7.0        5.0        10.0       10.0
vercel/ai                      6.7    6.2        6.4        10.0       3.0
```

## Headline Options

Use these for the main post, teaser, or asset overlays:

1. `Move fast without importing nonsense into your AI app.`
2. `Before AI writes your next dependency into production, check the repo.`
3. `RSX gives vibe coders a fast repo sanity check before they ship.`

## 7-Day Posting Sequence

## Day 1: Problem Post

Title:

`Most vibe-coded apps inherit repo risk before anyone notices`

Body:

```text
AI is making it easier than ever to stitch together working apps fast.

It is also making it easier to pull in repos you have not actually vetted.

A few things that quietly become production debt:

- the repo looks active, but releases are stale
- the license is weak or unclear for commercial use
- maintenance/security signals are good enough to demo, not good enough to trust

That gap is exactly why I built RSX.

RSX is a CLI that scores GitHub repos for maintenance, activity, security, license clarity, and policy fit before you adopt a dependency.

If you want, drop a repo below and I will run it through RSX publicly.
```

Primary CTA:

`Comment with a repo you want checked.`

## Day 2: Live Repo Teardown

Title:

`This is what due diligence should feel like before you install or ship`

Body:

```text
Quick RSX compare on three repos builders in this community are likely to touch:

- openai/openai-agents-js
- crewAIInc/crewAI
- vercel/ai

RSX output:

openai/openai-agents-js  7.1
crewAIInc/crewAI         7.0
vercel/ai                6.7

The useful part is not just the score.

It tells you where the risk is coming from.

Example:
- openai/openai-agents-js scores well overall, but still needs targeted security review
- vercel/ai is strong on maintenance, but its license score changes the adoption conversation immediately

That is the whole point:
before a repo becomes part of your stack, you want the tradeoffs visible.
```

Primary CTA:

`Reply with a repo and I will break down the signals.`

## Day 3: Tool Release Post

Title:

`RSX is live: repo due diligence for builders who ship fast`

Body:

```text
I built RSX for AI coders, indie hackers, solo devs, and small teams that are moving fast and adopting dependencies even faster.

What it does:

- analyze a repo before you adopt it
- compare candidate repos side by side
- audit dependencies in a local project
- run policy checks before something gets locked into your workflow

Why now:

AI speeds up implementation, but it also speeds up sloppy dependency decisions.
If you are copying repos into prototypes or shipping fast from AI-generated suggestions, you need a fast sanity check before that becomes production debt.

Install:
go install hop.top/rsx/cmd/rsx@latest

Try this first:
rsx analyze openai/openai-agents-js

Repo:
https://github.com/hop-top/rsx

If it gives you a useful signal on a dependency you use, post the result here and star it on GitHub.
```

Primary CTA:

`Install RSX and run it on one repo or dependency you use.`

Secondary CTA:

`Post your result and star the repo if it earns a place in your workflow.`

## Day 4: Participation Prompt

Title:

`Drop a repo you are unsure about and I will run RSX on it`

Body:

```text
If you are evaluating a dependency, agent framework, OSS starter, or random GitHub repo you found through AI, drop it here.

I will run RSX on several of them publicly and explain the result in plain English.

Good candidates:

- agent frameworks
- UI libraries
- devtools
- starter repos
- packages you are about to commit to
```

Primary CTA:

`Comment with one repo you want checked.`

## Day 5: Use-Case Post

Title:

`Where RSX actually fits in a real build workflow`

Body:

```text
The useful pattern is not "run a score once and forget it."

RSX becomes useful in three moments:

1. Before adding a package you found through GitHub or AI
2. Before adopting a repo as the base for a feature or product
3. Before locking a dependency into a shipped AI app

Example workflow:

- rsx analyze owner/repo
- rsx compare repo-a repo-b repo-c
- rsx audit .
- rsx policy test owner/repo --policy strict-security

That takes you from curiosity to a repeatable dependency check.
```

Primary CTA:

`Try RSX on the next dependency decision you make this week.`

## Day 6: Social Proof Post

Title:

`What RSX surfaced this week`

Body template:

```text
A few things that stood out from the first wave of RSX usage:

- [X] new GitHub stars
- [Y] repo requests / comment threads
- most interesting repo checked: [repo]
- most common surprise: [insight]

The pattern so far:
people do not need more repos to choose from, they need faster visibility into what they are actually adopting.

If you have already tried RSX, reply with the repo you checked and what changed your mind.
```

Primary CTA:

`Reply with the repo you checked and the signal that mattered most.`

## Day 7: Roundup + Next Step

Title:

`What RSX is good at today, and what I want to improve next`

Body:

```text
One week in, here is the clearest use for RSX:

it gives fast-moving builders a better first-pass check before a GitHub repo turns into a dependency decision.

What it is already good at:

- surfacing maintenance/activity/security/license tradeoffs quickly
- comparing candidate repos side by side
- turning vague "this feels sketchy" instincts into a concrete review starting point

Current limits:

- GitHub-focused today
- some signals are heuristic when upstream metadata is sparse
- security scoring is intentionally conservative unless RSX can verify more evidence directly

If you want to help shape it, the best next steps are:

- star the repo
- open an issue with a repo or signal you want supported
- post examples that felt surprisingly good or surprisingly sketchy

Repo:
https://github.com/hop-top/rsx
```

Primary CTA:

`Star the repo or send an example repo that should improve RSX next.`

## Pinned Comment

Use this under the main announcement post:

```text
Install:
go install hop.top/rsx/cmd/rsx@latest

First run:
rsx analyze openai/openai-agents-js

Repo:
https://github.com/hop-top/rsx

If you try it, reply with the repo you checked and star it if it was useful.
```

## Fast Reply Templates

Use these when people comment during the launch.

### Repo Request Reply

```text
Good candidate. I will run it through RSX and post the output with the main risk signals.
```

### First-Run Reply

```text
Perfect use case. The score matters less than the tradeoff breakdown. If you want, paste the output and I will help interpret it.
```

### Star Ask Reply

```text
If RSX saved you even one bad dependency choice, a GitHub star helps a lot:
https://github.com/hop-top/rsx
```

### Feedback Reply

```text
That is exactly the kind of repo/workflow edge case I want to tighten up next. If you can drop it in GitHub issues, I can track it properly.
```

## Demo Script

Keep the live walkthrough under 90 seconds.

```text
1. Start with the problem: AI speeds up code, not dependency judgment.
2. Show install command.
3. Run `rsx analyze openai/openai-agents-js`.
4. Call out one strong signal and one caution signal.
5. Run `rsx compare vercel/ai openai/openai-agents-js crewAIInc/crewAI`.
6. Explain that the goal is not a magical score, it is visible tradeoffs before adoption.
7. End with: "Try it on one repo you use and post the result."
```
