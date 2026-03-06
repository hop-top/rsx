# Architecture

## Layers

- `internal/config`: configuration loading and interactive setup
- `internal/github`: GitHub API collector
- `internal/manifest`: local manifest parsing and dependency extraction
- `internal/cache`: SQLite-backed local cache
- `internal/policy`: vetoes, multipliers, minimums, and policy profiles
- `internal/analyze`: orchestration and result assembly
- `internal/output`: pretty, JSON, and Markdown renderers
- `internal/tui`: Bubble Tea based cache explorer

## Flow

1. Normalize repository input or audit local manifests.
2. Collect GitHub and local evidence.
3. Enrich with optional security, package, and social signals.
4. Compute category scores.
5. Apply policy profiles.
6. Cache raw evidence and final results.
7. Render or export.
