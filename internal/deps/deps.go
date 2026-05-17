package deps

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"

	"github.com/guilyx/ohmyzsh-plugin-installer/internal/catalog"
	"github.com/guilyx/ohmyzsh-plugin-installer/internal/check"
)

type PackageManager int

const (
	PMUnknown PackageManager = iota
	PMBrew
	PMApt
	PMDnf
)

func DetectPackageManager() PackageManager {
	if _, err := exec.LookPath("brew"); err == nil {
		return PMBrew
	}
	if _, err := os.Stat("/etc/debian_version"); err == nil {
		if _, err := exec.LookPath("apt-get"); err == nil {
			return PMApt
		}
	}
	if _, err := exec.LookPath("dnf"); err == nil {
		return PMDnf
	}
	if runtime.GOOS == "linux" {
		if _, err := exec.LookPath("apt-get"); err == nil {
			return PMApt
		}
	}
	return PMUnknown
}

func PMName(pm PackageManager) string {
	switch pm {
	case PMBrew:
		return "brew"
	case PMApt:
		return "apt"
	case PMDnf:
		return "dnf"
	default:
		return "unknown"
	}
}

func IsInstalled(dep catalog.SystemDep) bool {
	cmd := dep.CheckCmd
	if cmd == "" {
		return true
	}
	if cmd == "nvm" {
		return os.Getenv("NVM_DIR") != "" || fileExists(os.Getenv("HOME")+"/.nvm/nvm.sh")
	}
	return check.CommandExists(cmd)
}

func fileExists(path string) bool {
	if path == "" {
		return false
	}
	_, err := os.Stat(path)
	return err == nil
}

type InstallOpts struct {
	UseSudo bool
	DryRun  bool
}

// DefaultInstallOpts enables sudo for apt/dnf when not root (avoids dpkg lock errors).
func DefaultInstallOpts(explicitSudo bool) InstallOpts {
	useSudo := explicitSudo
	if !useSudo {
		pm := DetectPackageManager()
		if (pm == PMApt || pm == PMDnf) && !isRoot() {
			useSudo = true
		}
	}
	return InstallOpts{UseSudo: useSudo}
}

func isRoot() bool {
	return syscall.Geteuid() == 0
}

func Install(dep catalog.SystemDep, pm PackageManager, opts InstallOpts) error {
	if IsInstalled(dep) {
		return nil
	}
	if script, ok := dep.Install["script"]; ok && script != "" {
		return installScript(script, opts)
	}
	pkg := packageName(dep, pm)
	if pkg == "" {
		return fmt.Errorf("no install package for %s via %s", dep.Name, PMName(pm))
	}
	return installPackage(pm, pkg, opts)
}

func packageName(dep catalog.SystemDep, pm PackageManager) string {
	switch pm {
	case PMBrew:
		return dep.Install["brew"]
	case PMApt:
		return dep.Install["apt"]
	case PMDnf:
		return dep.Install["dnf"]
	default:
		return ""
	}
}

func installPackage(pm PackageManager, pkg string, opts InstallOpts) error {
	var cmd *exec.Cmd
	switch pm {
	case PMBrew:
		cmd = exec.Command("brew", "install", pkg)
	case PMApt:
		if opts.UseSudo && !isRoot() {
			cmd = exec.Command("sudo", "apt-get", "install", "-y", pkg)
		} else {
			cmd = exec.Command("apt-get", "install", "-y", pkg)
		}
	case PMDnf:
		if opts.UseSudo && !isRoot() {
			cmd = exec.Command("sudo", "dnf", "install", "-y", pkg)
		} else {
			cmd = exec.Command("dnf", "install", "-y", pkg)
		}
	default:
		return fmt.Errorf("unsupported package manager")
	}
	if opts.DryRun {
		return nil
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func installScript(url string, opts InstallOpts) error {
	if opts.DryRun {
		return nil
	}
	cmd := exec.Command("bash", "-c", fmt.Sprintf("curl -fsSL %s | bash", url))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(), "PROFILE=false")
	return cmd.Run()
}

func MissingDeps(plugins []catalog.Plugin) []catalog.SystemDep {
	var missing []catalog.SystemDep
	seen := make(map[string]struct{})
	for _, p := range plugins {
		for _, d := range p.SystemDeps {
			if _, ok := seen[d.Name]; ok {
				continue
			}
			seen[d.Name] = struct{}{}
			if !IsInstalled(d) {
				missing = append(missing, d)
			}
		}
	}
	return missing
}

func InstallZsh(pm PackageManager, opts InstallOpts) error {
	return installPackage(pm, "zsh", opts)
}

func InstallGit(pm PackageManager, opts InstallOpts) error {
	return installPackage(pm, "git", opts)
}

func InstallOhMyZsh(opts InstallOpts) error {
	if opts.DryRun {
		return nil
	}
	script := `curl -fsSL https://raw.githubusercontent.com/ohmyzsh/ohmyzsh/master/tools/install.sh | RUNZSH=no CHSH=no sh`
	cmd := exec.Command("sh", "-c", script)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(),
		"RUNZSH=no",
		"CHSH=no",
	)
	return cmd.Run()
}

func FormatMissingList(deps []catalog.SystemDep) string {
	var names []string
	for _, d := range deps {
		names = append(names, d.Name)
	}
	return strings.Join(names, ", ")
}
