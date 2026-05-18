package catalog

import "testing"

func TestLoadAndValidate(t *testing.T) {
	cat, bundles, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cat.Plugins) < 30 {
		t.Fatalf("expected at least 30 plugins, got %d", len(cat.Plugins))
	}
	if len(bundles.Bundles) < 3 {
		t.Fatalf("expected at least 3 bundles, got %d", len(bundles.Bundles))
	}
}

func TestCheckConflicts(t *testing.T) {
	cat, _, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	p1, _ := cat.ByID("zsh-syntax-highlighting")
	p2, _ := cat.ByID("fast-syntax-highlighting")
	conflicts := CheckConflicts([]Plugin{*p1, *p2})
	if len(conflicts) == 0 {
		t.Fatal("expected conflict between syntax highlighters")
	}
}

func TestResolveBundle(t *testing.T) {
	cat, bundles, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	plugins, err := cat.ResolveBundle("essentials", bundles)
	if err != nil {
		t.Fatal(err)
	}
	if len(plugins) != 5 {
		t.Fatalf("essentials bundle should have 5 plugins, got %d", len(plugins))
	}
}
