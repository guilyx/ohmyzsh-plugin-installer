# omzpi

[![License: MIT](https://img.shields.io/badge/License-MIT-copper.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8.svg)](https://go.dev/)

**omzpi** is a terminal app for discovering, installing, and understanding [Oh My Zsh](https://ohmyzsh.sh/) plugins — with preflight checks, a curated catalog, and safe `.zshrc` edits.

```
 omzpi   v0.2.0
 Oh My Zsh Plugin Installer
 ─────────────────────────────────────
```

## Features

- **Preflight** — `zsh`, `git`, Oh My Zsh, `.zshrc`
- **My plugins** — see what's active, cloned-but-disabled, or missing on disk
- **Catalog** — 36+ curated plugins, search, categories, bundles
- **Resilient installs** — continues on failure; return to the main menu to retry
- **System deps** — `bat`, `fzf`, `thefuck`, etc. via brew/apt/dnf (sudo on Linux when needed)
- **Safe `.zshrc`** — backup before edit; syntax highlighters load last

## Install

```bash
git clone https://github.com/guilyx/ohmyzsh-plugin-installer.git
cd ohmyzsh-plugin-installer
make install    # → ~/.local/bin/omzpi
```

```bash
make install PREFIX=$HOME/.local   # default
make build && ./bin/omzpi          # run without installing
```

## Usage

### TUI

```bash
omzpi
```

The UI fills your terminal and reflows on resize (minimum **68×18** columns×rows).

| Key | Action |
|-----|--------|
| ↑/↓ | Navigate |
| Enter | Select / install |
| Space | Toggle selection (catalog) |
| `/` | Search |
| `c` | Cycle category |
| `i` | Installed-only filter |
| Esc | Back to menu |
| `t` | Toggle light / dark theme |
| q | Quit (from main menu) |

After changes: `source ~/.zshrc`

### CLI

```bash
omzpi check
omzpi status plugins    # .zshrc vs disk for each plugin
omzpi list
omzpi list bundles
omzpi install essentials --yes
omzpi install catalin-six --yes --dry-run
```

On Linux, apt/dnf installs use **sudo automatically** when not root (override with `--sudo` only if you need to force it).

## Plugin states

| State | Meaning |
|-------|---------|
| active | In `plugins=(...)` and ready |
| enabled · missing files | In `.zshrc` but clone missing |
| installed · not in .zshrc | Cloned but not enabled |
| available | OMZ built-in, not enabled |

Details: [`docs/plugin-states.md`](docs/plugin-states.md)

## Bundles

| ID | Plugins |
|----|---------|
| `essentials` | git, autosuggestions, syntax-highlighting, z, history-substring-search |
| `catalin-six` | git, autosuggestions, syntax-highlighting, you-should-use, zsh-bat |
| `devops` | git, docker, docker-compose, kubectl, aws, npm |

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Bug reports: [open an issue](https://github.com/guilyx/ohmyzsh-plugin-installer/issues/new/choose).

## Development

```bash
make test
make build
```

Catalog: [`catalog/plugins.yaml`](catalog/plugins.yaml), [`catalog/bundles.yaml`](catalog/bundles.yaml)

## License

[MIT](LICENSE) © Erwin Lejeune
