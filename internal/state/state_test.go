package state

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/guilyx/ohmyzsh-plugin-installer/internal/catalog"
	"github.com/guilyx/ohmyzsh-plugin-installer/internal/check"
)

func TestClassifyGitPlugin(t *testing.T) {
	dir := t.TempDir()
	pluginsDir := filepath.Join(dir, "custom", "plugins")
	if err := os.MkdirAll(filepath.Join(pluginsDir, "zsh-autosuggestions"), 0o755); err != nil {
		t.Fatal(err)
	}
	zshrc := filepath.Join(dir, ".zshrc")
	if err := os.WriteFile(zshrc, []byte("plugins=(git zsh-autosuggestions)\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	env := &check.Env{
		Home:       dir,
		ZDotDir:    dir,
		ZshrcPath:  zshrc,
		ZshDir:     filepath.Join(dir, ".oh-my-zsh"),
		ZshCustom:  filepath.Join(dir, "custom"),
		PluginsDir: pluginsDir,
	}

	p := catalog.Plugin{
		ID:   "zsh-autosuggestions",
		Name: "zsh-autosuggestions",
		Install: catalog.InstallSpec{
			Kind:     "git",
			DestName: "zsh-autosuggestions",
		},
	}
	inRC := map[string]bool{"zsh-autosuggestions": true}
	if got := classify(p, env, inRC); got != StatusActive {
		t.Fatalf("want active, got %s", got)
	}

	delete(inRC, "zsh-autosuggestions")
	if got := classify(p, env, inRC); got != StatusInstalledUnused {
		t.Fatalf("want installed-unused, got %s", got)
	}
}
