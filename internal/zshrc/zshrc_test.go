package zshrc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParsePlugins(t *testing.T) {
	content := `export ZSH="$HOME/.oh-my-zsh"
plugins=(git docker npm)
source $ZSH/oh-my-zsh.sh
`
	got := ParsePlugins(content)
	want := []string{"git", "docker", "npm"}
	if len(got) != len(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
}

func TestMergePluginsSyntaxHighlightingLast(t *testing.T) {
	merged := MergePlugins(
		[]string{"git", "zsh-syntax-highlighting", "docker"},
		[]string{"zsh-autosuggestions"},
	)
	last := merged[len(merged)-1]
	if last != "zsh-syntax-highlighting" {
		t.Fatalf("expected syntax-highlighting last, got %v", merged)
	}
	if merged[0] != "git" {
		t.Fatalf("unexpected order: %v", merged)
	}
}

func TestUpdatePluginsCreatesBackup(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".zshrc")
	original := "plugins=(git)\n"
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	backup, err := UpdatePlugins(path, []string{"zsh-autosuggestions", "zsh-syntax-highlighting"})
	if err != nil {
		t.Fatal(err)
	}
	if backup == "" {
		t.Fatal("expected backup path")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "zsh-autosuggestions") {
		t.Fatalf("missing plugin in: %s", data)
	}
	if !strings.HasSuffix(strings.TrimSpace(string(data)), "zsh-syntax-highlighting") &&
		!strings.Contains(string(data), "zsh-syntax-highlighting\n)") {
		plugins := ParsePlugins(string(data))
		if len(plugins) == 0 || plugins[len(plugins)-1] != "zsh-syntax-highlighting" {
			t.Fatalf("syntax-highlighting not last: %v", plugins)
		}
	}
}

func TestConflictOrderingBothHighlighters(t *testing.T) {
	merged := reorderPlugins([]string{"fast-syntax-highlighting", "git", "zsh-autosuggestions"})
	if merged[len(merged)-1] != "fast-syntax-highlighting" {
		t.Fatalf("expected fast-syntax-highlighting last, got %v", merged)
	}
}
