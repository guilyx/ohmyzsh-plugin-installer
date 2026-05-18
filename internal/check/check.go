package check

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	StatusOK      = "ok"
	StatusMissing = "missing"
	StatusWarn    = "warn"
)

type Env struct {
	Home       string
	ZDotDir    string
	ZshrcPath  string
	ZshPath    string
	GitPath    string
	ZshDir     string
	ZshCustom  string
	PluginsDir string
	Shell      string
}

type Result struct {
	Name    string
	Status  string
	Message string
}

func DetectEnv() *Env {
	home, _ := os.UserHomeDir()
	zdot := os.Getenv("ZDOTDIR")
	if zdot == "" {
		zdot = home
	}
	zsh := os.Getenv("ZSH")
	if zsh == "" {
		zsh = filepath.Join(home, ".oh-my-zsh")
	}
	custom := os.Getenv("ZSH_CUSTOM")
	if custom == "" {
		custom = filepath.Join(zsh, "custom")
	}
	return &Env{
		Home:       home,
		ZDotDir:    zdot,
		ZshrcPath:  filepath.Join(zdot, ".zshrc"),
		ZshPath:    lookPath("zsh"),
		GitPath:    lookPath("git"),
		ZshDir:     zsh,
		ZshCustom:  custom,
		PluginsDir: filepath.Join(custom, "plugins"),
		Shell:      os.Getenv("SHELL"),
	}
}

func lookPath(name string) string {
	p, err := exec.LookPath(name)
	if err != nil {
		return ""
	}
	return p
}

func RunPreflight(env *Env) []Result {
	var results []Result

	if env.ZshPath != "" {
		out, _ := exec.Command(env.ZshPath, "--version").Output()
		results = append(results, Result{
			Name:    "zsh",
			Status:  StatusOK,
			Message: strings.TrimSpace(string(out)),
		})
	} else {
		results = append(results, Result{
			Name:    "zsh",
			Status:  StatusMissing,
			Message: "zsh not found in PATH",
		})
	}

	if env.GitPath != "" {
		out, _ := exec.Command(env.GitPath, "--version").Output()
		results = append(results, Result{
			Name:    "git",
			Status:  StatusOK,
			Message: strings.TrimSpace(string(out)),
		})
	} else {
		results = append(results, Result{
			Name:    "git",
			Status:  StatusMissing,
			Message: "git not found in PATH",
		})
	}

	if info, err := os.Stat(env.ZshDir); err == nil && info.IsDir() {
		results = append(results, Result{
			Name:    "oh-my-zsh",
			Status:  StatusOK,
			Message: env.ZshDir,
		})
	} else {
		results = append(results, Result{
			Name:    "oh-my-zsh",
			Status:  StatusMissing,
			Message: "Oh My Zsh not installed at " + env.ZshDir,
		})
	}

	if _, err := os.Stat(env.ZshrcPath); err == nil {
		results = append(results, Result{
			Name:    ".zshrc",
			Status:  StatusOK,
			Message: env.ZshrcPath,
		})
	} else {
		results = append(results, Result{
			Name:    ".zshrc",
			Status:  StatusWarn,
			Message: "not found at " + env.ZshrcPath,
		})
	}

	if env.Shell != "" && !strings.Contains(env.Shell, "zsh") {
		results = append(results, Result{
			Name:    "default-shell",
			Status:  StatusWarn,
			Message: "default shell is " + env.Shell + " (consider chsh to zsh)",
		})
	}

	return results
}

func HasMissingRequired(results []Result) bool {
	for _, r := range results {
		if r.Status == StatusMissing && (r.Name == "zsh" || r.Name == "git" || r.Name == "oh-my-zsh") {
			return true
		}
	}
	return false
}

func PluginInstalled(env *Env, destName string) bool {
	if destName == "" {
		return false
	}
	path := filepath.Join(env.PluginsDir, destName)
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func CommandExists(cmd string) bool {
	_, err := exec.LookPath(cmd)
	return err == nil
}
