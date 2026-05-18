package catalog

import (
	"fmt"
	"io/fs"
	"strings"

	catdata "github.com/guilyx/ohmyzsh-plugin-installer/catalog"
	"gopkg.in/yaml.v3"
)

type InstallSpec struct {
	Kind          string `yaml:"kind"`
	Repo          string `yaml:"repo"`
	DestName      string `yaml:"dest_name"`
	InstallScript string `yaml:"install_script"`
}

type SystemDep struct {
	Name     string            `yaml:"name"`
	CheckCmd string            `yaml:"check_cmd"`
	Install  map[string]string `yaml:"install"`
}

type Plugin struct {
	ID          string      `yaml:"id"`
	Name        string      `yaml:"name"`
	DisplayName string      `yaml:"display_name"`
	Description string      `yaml:"description"`
	Category    string      `yaml:"category"`
	Install     InstallSpec `yaml:"install"`
	Docs        []string    `yaml:"docs"`
	Requires    []string    `yaml:"requires"`
	SystemDeps  []SystemDep `yaml:"system_deps"`
	Conflicts   []string    `yaml:"conflicts"`
	Notes       string      `yaml:"notes"`
}

type Bundle struct {
	ID          string   `yaml:"id"`
	DisplayName string   `yaml:"display_name"`
	Description string   `yaml:"description"`
	Plugins     []string `yaml:"plugins"`
}

type Catalog struct {
	Plugins []Plugin `yaml:"plugins"`
}

type BundleList struct {
	Bundles []Bundle `yaml:"bundles"`
}

func Load() (*Catalog, *BundleList, error) {
	pluginsData, err := fs.ReadFile(catdata.FS, "plugins.yaml")
	if err != nil {
		return nil, nil, fmt.Errorf("read plugins.yaml: %w", err)
	}
	bundlesData, err := fs.ReadFile(catdata.FS, "bundles.yaml")
	if err != nil {
		return nil, nil, fmt.Errorf("read bundles.yaml: %w", err)
	}

	var cat Catalog
	if err := yaml.Unmarshal(pluginsData, &cat); err != nil {
		return nil, nil, fmt.Errorf("parse plugins.yaml: %w", err)
	}
	var bundles BundleList
	if err := yaml.Unmarshal(bundlesData, &bundles); err != nil {
		return nil, nil, fmt.Errorf("parse bundles.yaml: %w", err)
	}

	if err := Validate(&cat, &bundles); err != nil {
		return nil, nil, err
	}
	return &cat, &bundles, nil
}

func Validate(cat *Catalog, bundles *BundleList) error {
	seen := make(map[string]struct{})
	for _, p := range cat.Plugins {
		if p.ID == "" {
			return fmt.Errorf("plugin missing id")
		}
		if _, ok := seen[p.ID]; ok {
			return fmt.Errorf("duplicate plugin id: %s", p.ID)
		}
		seen[p.ID] = struct{}{}
		if p.Name == "" {
			return fmt.Errorf("plugin %s missing name", p.ID)
		}
		switch p.Install.Kind {
		case "git", "standalone":
			if p.Install.Repo == "" {
				return fmt.Errorf("plugin %s: %s install requires repo", p.ID, p.Install.Kind)
			}
		}
	}

	pluginIDs := make(map[string]struct{})
	for id := range seen {
		pluginIDs[id] = struct{}{}
	}
	for _, b := range bundles.Bundles {
		for _, pid := range b.Plugins {
			if _, ok := pluginIDs[pid]; !ok {
				return fmt.Errorf("bundle %s references unknown plugin %s", b.ID, pid)
			}
		}
	}
	return nil
}

func (c *Catalog) ByID(id string) (*Plugin, bool) {
	for i := range c.Plugins {
		if c.Plugins[i].ID == id {
			return &c.Plugins[i], true
		}
	}
	return nil, false
}

func (c *Catalog) ResolveIDs(ids []string) ([]Plugin, error) {
	var out []Plugin
	for _, id := range ids {
		p, ok := c.ByID(id)
		if !ok {
			return nil, fmt.Errorf("unknown plugin: %s", id)
		}
		out = append(out, *p)
	}
	return out, nil
}

func (c *Catalog) ResolveBundle(bundleID string, bundles *BundleList) ([]Plugin, error) {
	for _, b := range bundles.Bundles {
		if b.ID == bundleID {
			return c.ResolveIDs(b.Plugins)
		}
	}
	return nil, fmt.Errorf("unknown bundle: %s", bundleID)
}

// CheckConflicts returns conflicting plugin IDs among the selection.
func CheckConflicts(selected []Plugin) []string {
	idSet := make(map[string]struct{})
	for _, p := range selected {
		idSet[p.ID] = struct{}{}
	}
	var conflicts []string
	for _, p := range selected {
		for _, c := range p.Conflicts {
			if _, ok := idSet[c]; ok {
				conflicts = append(conflicts, fmt.Sprintf("%s conflicts with %s", p.ID, c))
			}
		}
	}
	return conflicts
}

func (c *Catalog) Categories() []string {
	seen := make(map[string]struct{})
	var cats []string
	for _, p := range c.Plugins {
		cat := p.Category
		if cat == "" {
			cat = "other"
		}
		if _, ok := seen[cat]; !ok {
			seen[cat] = struct{}{}
			cats = append(cats, cat)
		}
	}
	return cats
}

func (c *Catalog) Filter(category, query string) []Plugin {
	query = strings.ToLower(strings.TrimSpace(query))
	var out []Plugin
	for _, p := range c.Plugins {
		if category != "" && category != "all" && p.Category != category {
			continue
		}
		if query != "" {
			hay := strings.ToLower(p.ID + " " + p.DisplayName + " " + p.Description)
			if !strings.Contains(hay, query) {
				continue
			}
		}
		out = append(out, p)
	}
	return out
}
