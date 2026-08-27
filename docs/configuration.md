# Configuration

`rsx` merges built-in defaults with the user config file, then applies
environment overrides.

## Config File

`$XDG_CONFIG_HOME/rsx/config.yaml`

Default user preferences. This is where `rsx config init` writes its results.

## Key Settings

| Key | Type | Description | Default |
|-----|------|-------------|---------|
| `default_mode` | `string` | Analysis depth: `quick` or `deep`. | `quick` |
| `default_policy` | `string` | Built-in policy: `balanced`, `commercial`, `strict-security`. | `balanced` |
| `ai.enabled` | `bool` | Enable AI-backed recommendation summaries. | `false` |
| `cache.ttl` | `duration` | How long to keep analysis results (e.g. `24h`). | `24h` |

## Secrets

`rsx` uses `kit/storage/secret` to manage sensitive tokens. By default, it
uses the `env` backend (environment variables).

- `GITHUB_TOKEN`: Recommended for higher rate limits.
- `OPENAI_API_KEY`: Required if `ai.enabled` is `true`.

The `env` backend is read-only: export these variables in your shell.

## Overrides

Per-command flags override the configured defaults:

- `--policy-profile <name>` (`-P`): Override the default policy for one command.
- `--mode deep`: Override the analysis depth.

Environment overrides:

- `RSX_CACHE_PATH`: Override the SQLite cache path (`cache.path`).
