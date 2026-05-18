package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/guilyx/ohmyzsh-plugin-installer/internal/catalog"
	"github.com/guilyx/ohmyzsh-plugin-installer/internal/check"
	"github.com/guilyx/ohmyzsh-plugin-installer/internal/install"
	"github.com/guilyx/ohmyzsh-plugin-installer/internal/meta"
	"github.com/guilyx/ohmyzsh-plugin-installer/internal/state"
	"github.com/guilyx/ohmyzsh-plugin-installer/internal/tui"
)

func main() {
	yes, sudo, dryRun, args := parseFlags(os.Args[1:])
	env := check.DetectEnv()

	cat, bundles, err := catalog.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "catalog error: %v\n", err)
		os.Exit(1)
	}

	if len(args) == 0 {
		if err := tui.Run(cat, bundles, env); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	switch args[0] {
	case "check", "status":
		if len(args) > 1 && args[1] == "plugins" {
			runPluginStatus(env, cat)
		} else {
			runCheck(env)
		}
	case "list", "ls":
		runList(cat, bundles, args[1:])
	case "install":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: omzpi install <plugin-id|bundle-id>...")
			os.Exit(1)
		}
		runInstall(cat, bundles, env, args[1:], yes, sudo, dryRun)
	case "version", "-v", "--version":
		fmt.Println(meta.Name, meta.Version)
	case "help", "-h", "--help":
		printHelp()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", args[0])
		printHelp()
		os.Exit(1)
	}
}

func parseFlags(argv []string) (yes, sudo, dryRun bool, remaining []string) {
	for _, a := range argv {
		switch a {
		case "--yes", "-y":
			yes = true
		case "--sudo":
			sudo = true
		case "--dry-run":
			dryRun = true
		default:
			remaining = append(remaining, a)
		}
	}
	return yes, sudo, dryRun, remaining
}

func printHelp() {
	fmt.Printf(`%s — %s (v%s)

Usage:
  %s                  Interactive TUI wizard
  %s check            Run preflight checks
  %s status plugins   Show plugin states (.zshrc vs disk)
  %s list             List catalog plugins
  %s list bundles     List curated bundles
  %s install <id>     Install plugin(s) or bundle
  %s version          Show version

Flags:
  --yes      Non-interactive install
  --sudo     Force sudo for apt/dnf (auto-enabled on Linux when needed)
  --dry-run  Preview actions without changes

Examples:
  %s install essentials --yes
  %s install zsh-autosuggestions zsh-syntax-highlighting --yes
  %s status plugins

Docs: %s
Issues: %s
`, meta.Name, meta.Tagline, meta.Version,
		meta.Name, meta.Name, meta.Name, meta.Name, meta.Name, meta.Name, meta.Name,
		meta.Name, meta.Name, meta.Name,
		meta.RepoURL, meta.IssuesURL)
}

func runCheck(env *check.Env) {
	results := check.RunPreflight(env)
	exitCode := 0
	for _, r := range results {
		icon := "✓"
		switch r.Status {
		case check.StatusMissing:
			icon = "✗"
			exitCode = 1
		case check.StatusWarn:
			icon = "!"
		}
		fmt.Printf("[%s] %s: %s\n", icon, r.Name, r.Message)
	}
	if exitCode != 0 {
		os.Exit(exitCode)
	}
}

func runPluginStatus(env *check.Env, cat *catalog.Catalog) {
	entries, err := state.Scan(env, cat)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Status.SortOrder() != entries[j].Status.SortOrder() {
			return entries[i].Status.SortOrder() < entries[j].Status.SortOrder()
		}
		return entries[i].Plugin.ID < entries[j].Plugin.ID
	})
	for _, e := range entries {
		if !e.IsManaged() {
			continue
		}
		fmt.Printf("%-28s %-22s %s\n", e.Plugin.ID, e.Status.Label(), e.Detail)
	}
}

func runList(cat *catalog.Catalog, bundles *catalog.BundleList, args []string) {
	if len(args) > 0 && args[0] == "bundles" {
		for _, b := range bundles.Bundles {
			fmt.Printf("%s\t%s\tplugins: %s\n", b.ID, b.DisplayName, strings.Join(b.Plugins, ", "))
		}
		return
	}

	category := ""
	for i := 0; i < len(args); i++ {
		if args[i] == "--category" && i+1 < len(args) {
			category = args[i+1]
		}
	}

	plugins := cat.Filter(category, "")
	for _, p := range plugins {
		kind := p.Install.Kind
		fmt.Printf("%s\t%s\t[%s] %s\n", p.ID, p.Name, kind, p.DisplayName)
	}
}

func runInstall(cat *catalog.Catalog, bundles *catalog.BundleList, env *check.Env, ids []string, yes, sudo, dryRun bool) {
	if !yes && !dryRun {
		fmt.Fprintln(os.Stderr, "use --yes to confirm install (or use interactive TUI)")
		os.Exit(1)
	}

	var plugins []catalog.Plugin
	for _, id := range ids {
		if p, ok := cat.ByID(id); ok {
			plugins = append(plugins, *p)
			continue
		}
		bundlePlugins, err := cat.ResolveBundle(id, bundles)
		if err == nil {
			plugins = append(plugins, bundlePlugins...)
			continue
		}
		fmt.Fprintf(os.Stderr, "unknown plugin or bundle: %s\n", id)
		os.Exit(1)
	}

	seen := make(map[string]struct{})
	var unique []catalog.Plugin
	for _, p := range plugins {
		if _, ok := seen[p.ID]; ok {
			continue
		}
		seen[p.ID] = struct{}{}
		unique = append(unique, p)
	}
	plugins = unique

	if conflicts := catalog.CheckConflicts(plugins); len(conflicts) > 0 {
		fmt.Fprintf(os.Stderr, "conflicts: %s\n", strings.Join(conflicts, "; "))
		os.Exit(1)
	}

	summary, err := install.Run(plugins, install.Options{
		Env:             env,
		UseSudo:         sudo,
		ExplicitSudo:    sudo,
		DryRun:          dryRun,
		ContinueOnError: true,
	})
	for _, r := range summary.Steps {
		status := "ok"
		if r.Err != nil {
			status = "error"
		}
		fmt.Printf("[%s] %s %s: %s\n", status, r.Action, r.PluginID, r.Message)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "install aborted: %v\n", err)
		os.Exit(1)
	}
	if summary.HadFailures {
		fmt.Fprintf(os.Stderr, "\nCompleted with %d error(s). Report: %s\n", summary.FailedCount, meta.IssuesURL)
		os.Exit(1)
	}
	fmt.Printf("\nDone. Run: source %s\n", env.ZshrcPath)
}
