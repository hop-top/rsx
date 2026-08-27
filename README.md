# rsx

> [!WARNING]
> **🚧 Do Not Use — History Will Be Rewritten 🚧**
>
> This repo is undergoing major restructuring as we selectively
> open-source internal tools built at
> [Idea Crafters LLC](https://ideacrafters.com). Git history **will be
> force-pushed and rewritten** multiple times. Do not fork, clone, or
> depend on this repo in any capacity until we tag a stable release.

`rsx` is a Go CLI for Repo Signal Extraction: it scores GitHub repositories for
maintenance, activity, security, license clarity, and policy fit before you
adopt a dependency.

It is designed for quick dependency triage, local manifest audits, and
policy-driven comparisons between candidate repositories.

## Install

```bash
go install hop.top/rsx/cmd/rsx@latest
```

Build from source:

```bash
make build
./bin/rsx version
```

## Quick Start

Analyze a repository:

```bash
rsx analyze charmbracelet/bubbletea
```

Audit dependencies in the current project:

```bash
rsx audit .
```

Compare a few candidates side by side:

```bash
rsx compare charmbracelet/bubbletea spf13/cobra golang/go
```

Run a policy gate in CI:

```bash
rsx policy test charmbracelet/bubbletea --policy-profile strict-security
```

Browse cached analyses in the TUI:

```bash
rsx browse
```

## Commands

`rsx` supports the following public commands:

- `rsx analyze <owner/repo|github-url> [more repos...]`
- `rsx audit [path]`
- `rsx explain <owner/repo|github-url>`
- `rsx browse`
- `rsx compare <owner/repo> <owner/repo> [more repos...]`
- `rsx policy test <owner/repo|github-url|path>`
- `rsx licensed cache [path]` and `rsx licensed status [path]`
- `rsx serve`
- `rsx config init` (plus `set` and `show`)
- `rsx alias`
- `rsx version`

If you pass a repository directly to `rsx`, it behaves like `rsx analyze`.

## Configuration

Default config path:

```text
$XDG_CONFIG_HOME/rsx/config.yaml
```

Default cache path:

```text
$XDG_CACHE_HOME/rsx/cache.db
```

On systems without XDG overrides, `rsx` falls back to the OS-specific user
config and cache directories.

### Environment Variables

- `GITHUB_TOKEN`: optional GitHub token for higher API limits and private access
  where allowed
- `OPENAI_API_KEY`: optional key that enables AI post-processing in local config
- `RSX_CACHE_PATH`: override the SQLite cache path

## Output

Example analysis output:

```text
owner/repo
PASS  score 7.4/10  mode quick  policy balanced
short repository description
stars 1234  forks 98  open issues 12  open PRs 4
latest release v1.2.3  contributors 21  maintainers 3

Overall score 7.4/10. Activity 7.1, maintenance 7.8, security 6.9, and license 9.0 are the main decision signals.

Categories
  Activity         7.1  Current pace of work and maintainer activity
  Adoption         5.5  External usage and registry reach
  Community        6.0  Contributor and support surface
  Docs             5.0  Documentation and maintainer guidance
  License          9.0  Commercial fit and legal clarity
  Maintenance      7.8  Sustainability and freshness
  Release hygiene  6.0  Release cadence and publication quality
  Security         6.9  Security posture and vulnerability evidence
```

Use `--json` for machine-readable output and `--markdown` for a compact
Markdown report.

## Exit Codes

- `0`: success, or policy passed
- `1`: runtime or configuration error
- `2`: usage error (rejected flag or argument, `USAGE` envelope)
- `3`: policy gate failed
- `5`: authentication failure (repo host rejected the request, `UNAUTHORIZED` envelope)

## Current Limitations

- Repository analysis is GitHub-focused today.
- Some signals are heuristic or incomplete when repository metadata is sparse.
- AI post-processing is optional and off by default.
- Security posture scoring is conservative unless `rsx` can verify repository
  files or upstream evidence directly.

## Development

```bash
make tidy
make test
make vet
make build
```

## Docs

- [Architecture](docs/architecture.md)
- [Output schema](docs/output-schema.md)
- [Policies](docs/policies.md)
- [Scoring](docs/scoring.md)
- [Sources](docs/sources.md)

## License

MIT. See [LICENSE](LICENSE).
