package state

import (
	"os"
	"path/filepath"

	"github.com/guilyx/ohmyzsh-plugin-installer/internal/catalog"
	"github.com/guilyx/ohmyzsh-plugin-installer/internal/check"
	"github.com/guilyx/ohmyzsh-plugin-installer/internal/zshrc"
)

// Status describes how a catalog plugin relates to disk and .zshrc.
type Status string

const (
	StatusActive          Status = "active"           // enabled in .zshrc and satisfied on disk
	StatusEnabledMissing  Status = "enabled-missing"  // in .zshrc but custom plugin not cloned
	StatusInstalledUnused Status = "installed-unused" // on disk but not in .zshrc
	StatusAvailable       Status = "available"      // OMZ built-in, not enabled
	StatusNotInstalled    Status = "not-installed"  // custom plugin not cloned
	StatusStandalone      Status = "standalone"     // special install (e.g. fzf), not in plugins=()
)

func (s Status) Label() string {
	switch s {
	case StatusActive:
		return "active"
	case StatusEnabledMissing:
		return "enabled · missing files"
	case StatusInstalledUnused:
		return "installed · not in .zshrc"
	case StatusAvailable:
		return "available"
	case StatusNotInstalled:
		return "not installed"
	case StatusStandalone:
		return "standalone"
	default:
		return string(s)
	}
}

func (s Status) SortOrder() int {
	switch s {
	case StatusActive:
		return 0
	case StatusEnabledMissing:
		return 1
	case StatusInstalledUnused:
		return 2
	case StatusStandalone:
		return 3
	case StatusAvailable:
		return 4
	case StatusNotInstalled:
		return 5
	default:
		return 9
	}
}

// Entry is one plugin with resolved status.
type Entry struct {
	Plugin catalog.Plugin
	Status Status
	Detail string
}

// Scan evaluates every catalog plugin against the current environment.
func Scan(env *check.Env, cat *catalog.Catalog) ([]Entry, error) {
	zshrcPlugins, err := loadZshrcPlugins(env.ZshrcPath)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	inRC := make(map[string]bool)
	for _, n := range zshrcPlugins {
		inRC[n] = true
	}

	var entries []Entry
	for _, p := range cat.Plugins {
		entries = append(entries, Entry{
			Plugin: p,
			Status: classify(p, env, inRC),
			Detail: detailFor(p, env, inRC),
		})
	}
	return entries, nil
}

func loadZshrcPlugins(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return zshrc.ParsePlugins(string(data)), nil
}

func classify(p catalog.Plugin, env *check.Env, inRC map[string]bool) Status {
	enabled := inRC[p.Name]

	switch p.Install.Kind {
	case "standalone":
		if standalonePresent(p, env) {
			return StatusStandalone
		}
		return StatusNotInstalled
	case "builtin", "external":
		if enabled {
			return StatusActive
		}
		return StatusAvailable
	case "git":
		onDisk := check.PluginInstalled(env, p.Install.DestName)
		if enabled && onDisk {
			return StatusActive
		}
		if enabled && !onDisk {
			return StatusEnabledMissing
		}
		if !enabled && onDisk {
			return StatusInstalledUnused
		}
		return StatusNotInstalled
	default:
		if enabled {
			return StatusActive
		}
		return StatusNotInstalled
	}
}

func detailFor(p catalog.Plugin, env *check.Env, inRC map[string]bool) string {
	switch classify(p, env, inRC) {
	case StatusActive:
		if p.Install.Kind == "builtin" {
			return "enabled in .zshrc (Oh My Zsh built-in)"
		}
		return "enabled in .zshrc"
	case StatusEnabledMissing:
		return "listed in .zshrc but not found at " + filepath.Join(env.PluginsDir, p.Install.DestName)
	case StatusInstalledUnused:
		return "cloned at " + filepath.Join(env.PluginsDir, p.Install.DestName) + " · add to .zshrc to enable"
	case StatusAvailable:
		return "built into Oh My Zsh · add to plugins=() to enable"
	case StatusStandalone:
		home, _ := os.UserHomeDir()
		return "present at " + filepath.Join(home, p.Install.DestName)
	default:
		return "not on disk"
	}
}

func standalonePresent(p catalog.Plugin, env *check.Env) bool {
	home := env.Home
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	dest := p.Install.DestName
	if dest == "" {
		return false
	}
	path := filepath.Join(home, dest)
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// FilterByStatus returns entries matching any of the given statuses.
func FilterByStatus(entries []Entry, statuses ...Status) []Entry {
	want := make(map[Status]bool)
	for _, s := range statuses {
		want[s] = true
	}
	var out []Entry
	for _, e := range entries {
		if want[e.Status] {
			out = append(out, e)
		}
	}
	return out
}

// IsManaged returns true if the plugin is on disk, in .zshrc, or standalone.
func (e Entry) IsManaged() bool {
	switch e.Status {
	case StatusActive, StatusEnabledMissing, StatusInstalledUnused, StatusStandalone:
		return true
	default:
		return false
	}
}
