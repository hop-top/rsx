# Scoring

## Categories

- `security`
- `maintenance`
- `activity`
- `adoption`
- `community`
- `docs`
- `license`
- `release_hygiene`

## Defaults

- Scores are normalized to `0..10`.
- Category score is derived from weighted metrics within that category.
- Overall score is the weighted average of category scores after multipliers and caps/floors.

## Vetoes And Multipliers

- Vetoes are evaluated after raw evidence is collected and before final pass/fail output.
- Multipliers adjust the influence of categories but never mutate raw evidence.
- Minimums can fail the analysis when a category or metric falls below a configured threshold.
