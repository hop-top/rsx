# Scoring

## Categories

Each category is scored `0..10` from the raw collected signals and
carries a fixed aggregation weight (weights sum to 1.0):

| Category          | Weight |
|-------------------|--------|
| `security`        | 0.22   |
| `maintenance`     | 0.18   |
| `activity`        | 0.16   |
| `adoption`        | 0.10   |
| `license`         | 0.10   |
| `community`       | 0.09   |
| `docs`            | 0.08   |
| `release_hygiene` | 0.07   |

## Pipeline

1. Collection gathers raw evidence (see `sources.md`).
2. Each category score is derived from weighted metrics within that
   category and clamped to `0..10`. These are the **raw** scores — what
   the repository actually measures — and they are what every rendered
   per-category score shows, regardless of profile.
3. The policy profile records its category multipliers. Multipliers
   never mutate the raw category scores or the underlying evidence;
   they only change how categories aggregate into the overall score.
4. Vetoes and threshold minimums are evaluated against the **raw**
   category scores (pre-multiplier). A profile demanding
   `security >= 7` means the repository's real security score is at
   least 7 — a multiplier can never buy a pass.
5. The overall score is the weighted average of each category's
   multiplied value, with each multiplied value clamped to `0..10`
   before weighting. This is where a profile's emphasis shows: a
   security-heavy profile moves the overall score through the
   security multiplier while the rendered security score stays raw.

## Reading The Output

- Per-category scores: raw measurements, profile-independent.
- `multiplier` on a category: the active profile's emphasis, already
  folded into the overall score.
- Overall score: profile-weighted aggregate of the (clamped)
  multiplied category values.
- Pass/fail: vetoes plus raw-score threshold gates.
