# Policies

Profiles combine three mechanisms (see `scoring.md` for the full
pipeline):

- **Multipliers** reweight aggregation: the overall score is
  recomputed from the multiplied, clamped category values. Rendered
  per-category scores stay raw.
- **Minimum scores** gate on the raw (pre-multiplier) category score.
- **Vetoes** fail the analysis outright on a disqualifying fact.

## Built-In Profiles

### `balanced`

- Multipliers: `security` x1.1.
- Archived repos fail.
- Unknown license lowers the license score but does not fail.

### `commercial`

- Multipliers: `license` x1.75, `security` x1.25.
- Minimum raw `license` score: 6.
- Non-commercial or unknown license fails.
- Archived repos fail.

### `strict-security`

- Multipliers: `security` x2 — security dominates the overall score.
- Minimum raw `security` score: 7. The gate reads the raw score, so
  the multiplier cannot lift a weak posture over the bar.
- Critical vulnerability evidence fails.
- Archived repos fail.
