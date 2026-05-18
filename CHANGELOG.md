# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Full-screen TUI layout that adapts to terminal size (min 68×18) with scrollable lists
- **`t` key** — toggle light / dark TUI theme (shown in header and footer)
- **My plugins** screen with status groups (active, enabled-but-missing, installed-unused, standalone)
- `omzpi status plugins` CLI command
- Plugin state model ([`docs/plugin-states.md`](docs/plugin-states.md))
- Resilient install pipeline (continues on step failure; TUI returns to main menu)
- GitHub issue link on install result screen
- OSS docs: CONTRIBUTING, LICENSE, issue templates, PR template
- Refreshed TUI theme (warm copper / charcoal palette)

### Fixed

- `make install` now installs to `~/.local/bin` instead of `~/go/bin` (which is often not on PATH)
- apt/dnf installs use sudo by default when not root (fixes dpkg lock permission errors)

### Added (initial)

- Terminal TUI wizard (`omzpi`) for installing Oh My Zsh plugins
- Preflight checks for zsh, git, and Oh My Zsh with guided remediation
- YAML plugin catalog with curated bundles (essentials, catalin-six, devops)
- Git clone install into `$ZSH_CUSTOM/plugins`, `.zshrc` merge with ordering rules
- System dependency installation via brew/apt/dnf (bat, fzf, thefuck, nvm)
- CLI flags: `check`, `list`, `install <id|bundle>`, `--yes`
