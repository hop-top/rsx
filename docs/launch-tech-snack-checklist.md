# RSX Tech Snack Launch Checklist

Use this as the operational checklist for the 7-day RSX launch in Tech Snack.

## Pre-Launch

- Confirm the GitHub repo is public and current: <https://github.com/hop-top/rsx>
- Confirm install command works from a clean machine:
  `go install hop.top/rsx/cmd/rsx@latest`
- Record one short terminal demo and export one still screenshot from it
- Prepare one `rsx compare` screenshot using launch-safe example repos
- Save the pinned comment text somewhere easy to paste
- Pre-write the Day 6 social proof post with placeholders for real numbers
- Open GitHub stars/issues/discussions in separate tabs for daily tracking

## Post QA

Run these checks before publishing each post.

- The first sentence makes the risk clear in under 10 seconds
- The post uses `AI coding safety` language, not generic OSS-tool language
- There is exactly one primary CTA
- Any optional second CTA is clearly secondary
- The install command is visible without extra clicks
- The GitHub link is present on Day 3 and Day 7
- No post sounds like enterprise security or compliance marketing

## Daily Runbook

### Day 1

- Publish the problem post
- Reply to every repo request the same day
- Note the most requested repo categories

### Day 2

- Publish the repo teardown with screenshot or clip
- Pin one comment that explains the tradeoff framing
- Save any surprising objections for the FAQ angle on Day 3 or Day 5

### Day 3

- Publish the main launch post
- Add the pinned comment immediately
- Monitor for install friction and answer setup questions quickly

### Day 4

- Publish the participation thread
- Reply publicly to several comments with actual RSX output or plain-English interpretation
- Favor recognizable builder repos over obscure examples

### Day 5

- Publish the workflow post
- Push `audit` and `policy test` as the next step after first use
- Note which workflow example gets the strongest reaction

### Day 6

- Fill in real metrics for stars, comments, and interesting repo checks
- Keep the tone factual
- Highlight one concrete surprise or lesson from usage

### Day 7

- Publish the roundup
- Ask for stars, issues, or example repos
- Turn strong comments into future README, issue, or content inputs

## Metrics To Track

Record one snapshot per day.

| Day | Post | GitHub stars | Meaningful comments | Repo requests | Reported installs/runs | Issues/discussions |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | Problem |  |  |  |  |  |
| 2 | Teardown |  |  |  |  |  |
| 3 | Release |  |  |  |  |  |
| 4 | Participation |  |  |  |  |  |
| 5 | Use case |  |  |  |  |  |
| 6 | Social proof |  |  |  |  |  |
| 7 | Roundup |  |  |  |  |  |

## Example Repos For Content

These repos already produced useful output locally and are safe defaults for
demo content:

- `openai/openai-agents-js`
- `crewAIInc/crewAI`
- `vercel/ai`

## Verification Notes

Local verification performed while preparing this launch pack:

- `make build`
- `/opt/homebrew/bin/go test ./...`
- `./bin/rsx analyze openai/openai-agents-js`
- `./bin/rsx compare vercel/ai openai/openai-agents-js crewAIInc/crewAI`

Relevant observed output:

- `openai/openai-agents-js` scored `7.1/10`
- `crewAIInc/crewAI` scored `7.0/10`
- `vercel/ai` scored `6.7/10`

Use fresh runs before publishing if launch timing is materially later than the
prep date.
