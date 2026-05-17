package install

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/guilyx/ohmyzsh-plugin-installer/internal/catalog"
	"github.com/guilyx/ohmyzsh-plugin-installer/internal/check"
	"github.com/guilyx/ohmyzsh-plugin-installer/internal/deps"
	"github.com/guilyx/ohmyzsh-plugin-installer/internal/zshrc"
)

type StepResult struct {
	PluginID string
	Action   string
	Message  string
	Err      error
}

func (r StepResult) OK() bool { return r.Err == nil }

type Summary struct {
	Steps        []StepResult
	HadFailures  bool
	FailedCount  int
	SuccessCount int
}

type Options struct {
	Env              *check.Env
	UseSudo          bool
	ExplicitSudo     bool // if false, DefaultInstallOpts applies for deps
	SkipDeps         bool
	DryRun           bool
	ContinueOnError  bool
}

func (o Options) depOpts() deps.InstallOpts {
	if o.ExplicitSudo || o.UseSudo {
		return deps.InstallOpts{UseSudo: o.UseSudo || o.ExplicitSudo, DryRun: o.DryRun}
	}
	opts := deps.DefaultInstallOpts(false)
	opts.DryRun = o.DryRun
	return opts
}

func Run(plugins []catalog.Plugin, opts Options) (Summary, error) {
	if conflicts := catalog.CheckConflicts(plugins); len(conflicts) > 0 {
		return Summary{}, fmt.Errorf("plugin conflicts: %v", conflicts)
	}

	var summary Summary
	continueOnError := true

	record := func(r StepResult) {
		summary.Steps = append(summary.Steps, r)
		if r.Err != nil {
			summary.HadFailures = true
			summary.FailedCount++
		} else {
			summary.SuccessCount++
		}
	}

	if !opts.SkipDeps {
		missing := deps.MissingDeps(plugins)
		pm := deps.DetectPackageManager()
		depOpts := opts.depOpts()
		if opts.ExplicitSudo {
			depOpts.UseSudo = opts.UseSudo
		}
		for _, d := range missing {
			r := StepResult{PluginID: d.Name, Action: "system-dep"}
			if opts.DryRun {
				sudoHint := ""
				if depOpts.UseSudo && (pm == deps.PMApt || pm == deps.PMDnf) {
					sudoHint = " (via sudo)"
				}
				r.Message = "would install " + d.Name + sudoHint
			} else {
				err := deps.Install(d, pm, depOpts)
				if err != nil {
					r.Err = err
					r.Message = err.Error()
				} else {
					r.Message = "installed " + d.Name
				}
			}
			record(r)
			if r.Err != nil && !continueOnError {
				return summary, r.Err
			}
		}
	}

	for _, p := range plugins {
		switch p.Install.Kind {
		case "builtin", "external":
			record(StepResult{
				PluginID: p.ID,
				Action:   "enable",
				Message:  "enable in .zshrc",
			})
		case "git":
			r, err := clonePlugin(p, opts)
			record(r)
			if err != nil && !continueOnError {
				return summary, err
			}
		case "standalone":
			r, err := installStandalone(p, opts)
			record(r)
			if err != nil && !continueOnError {
				return summary, err
			}
		default:
			r := StepResult{
				PluginID: p.ID,
				Action:   "error",
				Err:      fmt.Errorf("unknown install kind: %s", p.Install.Kind),
				Message:  "unknown install kind",
			}
			record(r)
		}
	}

	var names []string
	for _, p := range plugins {
		if p.Install.Kind != "standalone" {
			names = append(names, p.Name)
		}
	}

	if len(names) > 0 {
		if err := zshrc.EnsureZshrc(opts.Env.ZshrcPath); err != nil {
			r := StepResult{Action: "zshrc", Err: err, Message: err.Error()}
			record(r)
			return summary, nil
		}
		if opts.DryRun {
			record(StepResult{
				Action:  "zshrc",
				Message: fmt.Sprintf("would add plugins: %v", names),
			})
		} else {
			backup, err := zshrc.UpdatePlugins(opts.Env.ZshrcPath, names)
			if err != nil {
				record(StepResult{Action: "zshrc", Err: err, Message: err.Error()})
			} else {
				record(StepResult{
					Action:  "zshrc",
					Message: "updated " + opts.Env.ZshrcPath + " (backup: " + backup + ")",
				})
			}
		}
	}

	return summary, nil
}

func clonePlugin(p catalog.Plugin, opts Options) (StepResult, error) {
	r := StepResult{PluginID: p.ID, Action: "clone"}
	dest := filepath.Join(opts.Env.PluginsDir, p.Install.DestName)

	if check.PluginInstalled(opts.Env, p.Install.DestName) {
		r.Message = "already at " + dest
		return r, nil
	}

	if opts.DryRun {
		r.Message = "would clone " + p.Install.Repo
		return r, nil
	}

	if err := os.MkdirAll(opts.Env.PluginsDir, 0o755); err != nil {
		r.Err = err
		r.Message = err.Error()
		return r, err
	}

	cmd := exec.Command("git", "clone", "--depth", "1", p.Install.Repo, dest)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		r.Err = err
		r.Message = err.Error()
		return r, err
	}
	r.Message = "cloned to " + dest
	return r, nil
}

func installStandalone(p catalog.Plugin, opts Options) (StepResult, error) {
	r := StepResult{PluginID: p.ID, Action: "standalone"}
	home, _ := os.UserHomeDir()
	dest := filepath.Join(home, p.Install.DestName)

	if _, err := os.Stat(dest); err == nil {
		r.Message = "already at " + dest
	} else if opts.DryRun {
		r.Message = "would clone " + p.Install.Repo
		return r, nil
	} else {
		cmd := exec.Command("git", "clone", "--depth", "1", p.Install.Repo, dest)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			r.Err = err
			r.Message = err.Error()
			return r, err
		}
		r.Message = "cloned to " + dest
	}

	if p.Install.InstallScript != "" && !opts.DryRun {
		script := filepath.Join(dest, p.Install.InstallScript)
		if _, err := os.Stat(script); err == nil {
			cmd := exec.Command(script, "--all")
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			if err := cmd.Run(); err != nil {
				r.Err = err
				r.Message = err.Error()
				return r, fmt.Errorf("run install script: %w", err)
			}
			r.Message += "; ran install --all"
		}
	}
	return r, nil
}

func InstallRemediation(component string, pm deps.PackageManager, opts deps.InstallOpts) error {
	switch component {
	case "zsh":
		return deps.InstallZsh(pm, opts)
	case "git":
		return deps.InstallGit(pm, opts)
	case "oh-my-zsh":
		return deps.InstallOhMyZsh(deps.InstallOpts{UseSudo: opts.UseSudo, DryRun: opts.DryRun})
	default:
		return fmt.Errorf("unknown component: %s", component)
	}
}
