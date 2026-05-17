# Contributing to omzpi

Thanks for helping improve **omzpi**! This project is a terminal wizard for installing and managing Oh My Zsh plugins.

## Getting started

```bash
git clone https://github.com/guilyx/ohmyzsh-plugin-installer.git
cd ohmyzsh-plugin-installer
make test
make build
make install   # ~/.local/bin/omzpi
```

Requirements: Go 1.22+, `git`, and optionally `zsh` + Oh My Zsh for manual testing.

## What to work on

- **Catalog entries** — add or fix plugins in [`catalog/plugins.yaml`](catalog/plugins.yaml)
- **Bundles** — curated sets in [`catalog/bundles.yaml`](catalog/bundles.yaml)
- **Plugin state logic** — [`internal/state`](internal/state)
- **TUI** — [`internal/tui`](internal/tui) (Bubble Tea + Lip Gloss)
- **Install pipeline** — [`internal/install`](internal/install)

Open an issue before large changes so we can align on design.

## Pull request checklist

- [ ] `make test` passes
- [ ] New behavior has tests where practical
- [ ] [`CHANGELOG.md`](CHANGELOG.md) updated under **Unreleased**
- [ ] README or [`docs/`](docs/) updated if user-facing

## Code style

- Match existing package layout and naming
- Keep functions focused; prefer extending `internal/` packages over duplicating shell logic
- User-facing strings: clear, concise, no unnecessary jargon

## Reporting bugs

Use the [bug report template](.github/ISSUE_TEMPLATE/bug_report.yml) and include:

- OS / distro
- Output of `omzpi check`
- Output of `omzpi status plugins` (if relevant)
- What you expected vs what happened

## Adding a plugin to the catalog

1. Add an entry to `catalog/plugins.yaml` with `id`, `name`, `install.kind`, docs URL, and conflicts if any
2. Run `go test ./internal/catalog/...`
3. Verify with `omzpi list` and `omzpi status plugins`

See [`docs/plugin-states.md`](docs/plugin-states.md) for how status is computed.

## License

By contributing, you agree that your contributions will be licensed under the [MIT License](LICENSE).
