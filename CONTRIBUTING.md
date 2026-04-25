# Contributing

Thanks for your interest in contributing to `rsx`.

## Development

Prerequisites:

- Go 1.26+
- `git`
- `golangci-lint` for the optional lint target

Common commands:

```bash
make tidy
make test
make vet
make build
```

If `golangci-lint` is installed:

```bash
make lint
```

## Pull Requests

- Keep changes focused and avoid unrelated refactors.
- Add or update tests when behavior changes.
- Update `README.md` when user-facing commands, flags, or workflows change.
- Prefer deterministic behavior and explicit error messages.

## Reporting Bugs

Bug reports are most useful when they include:

- the command and exact arguments
- expected versus actual behavior
- `rsx version`
- operating system and Go version
- relevant output or logs

## Security

Please do not report vulnerabilities in public issues. Use GitHub Security
Advisories as described in [SECURITY.md](SECURITY.md).
