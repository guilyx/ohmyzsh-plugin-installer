# Plugin states

omzpi classifies each catalog plugin so the TUI and CLI can show accurate status.

## States

| State | Meaning |
|-------|---------|
| **active** | Listed in `plugins=(...)` and satisfied (cloned for custom plugins, or OMZ built-in) |
| **enabled · missing files** | In `.zshrc` but the custom plugin directory is missing |
| **installed · not in .zshrc** | Cloned under `$ZSH_CUSTOM/plugins` but not enabled |
| **available** | OMZ built-in, not in `plugins=(...)` |
| **not installed** | Custom plugin not cloned |
| **standalone** | Special layout (e.g. `~/.fzf`), not managed via `plugins=()` |

## Examples

- `zsh-autosuggestions` in `.zshrc` and present under `custom/plugins/` → **active**
- `zsh-autosuggestions` in `.zshrc` but folder deleted → **enabled · missing files**
- Cloned `you-should-use` but not in `plugins=(...)` → **installed · not in .zshrc**
- `docker` built-in, not in `plugins=(...)` → **available**

## CLI

```bash
omzpi status plugins
```

Shows all managed plugins (anything on disk, in `.zshrc`, or standalone).

## Implementation

See [`internal/state/state.go`](../internal/state/state.go).
