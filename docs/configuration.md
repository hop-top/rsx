# Configuration

`rsx` uses a layered configuration system. Settings are merged from project,
user, and environment levels.

## Config Files

### Project Level
`./.rsx.yaml`

Project-specific overrides, such as specific policy profiles or score
multipliers for the current repository's context.

### User Level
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

Use `rsx config set github_token <token>` to securely store a token in your
active secret provider.

## Overrides

The configuration can be overridden via command-line flags:

- `--config path/to/config.yaml`: Use a specific config file.
- `--policy-profile profile-name`: Override the default policy for one command.
- `--mode deep`: Override the analysis depth.
- `--offline`: Disable all network access and rely only on cache.
