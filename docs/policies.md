# Policies

## Built-In Profiles

### `balanced`

- Archived repos fail.
- Unknown license warns but does not fail.
- Missing social/support links do not fail.

### `commercial`

- Non-commercial or unknown license fails.
- Archived repos fail.
- Stale release cadence applies maintenance penalty.

### `strict-security`

- Archived repos fail.
- Critical vulnerability evidence can fail.
- Weak security posture heavily penalizes final score.
