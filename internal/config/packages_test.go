package config

import "testing"

func TestAllPackagesHaveCategory(t *testing.T) {
	categories := make(map[string]bool)
	for _, c := range Categories() {
		categories[c.Key] = true
	}

	for _, pkg := range AllPackages() {
		if !categories[pkg.Category] {
			t.Fatalf("package %q has unknown category: %q", pkg.Name, pkg.Category)
		}
	}
}

func TestNoDuplicatePackages(t *testing.T) {
	seen := make(map[string]bool)
	for _, pkg := range AllPackages() {
		key := string(pkg.Type) + ":" + pkg.Name
		if seen[key] {
			t.Fatalf("duplicate package: %s", key)
		}
		seen[key] = true
	}
}

func TestRequestedPackageSelection(t *testing.T) {
	selected := DefaultSelection()
	catalog := make(map[string]Package)
	for _, pkg := range AllPackages() {
		catalog[pkg.Name] = pkg
	}
	for _, name := range []string{"autojump", "btop", "flycut"} {
		if !selected[name] {
			t.Errorf("%s must be selected by default", name)
		}
	}
	for _, name := range []string{"ncdu", "opencode", "pi-coding-agent", "herdr-app", "monitorcontrol", "gopls", "go-task", "helm", "k3d", "kubernetes-cli", "pre-commit", "grype", "openspec"} {
		if _, found := catalog[name]; !found || selected[name] {
			t.Errorf("%s must be in the catalog and off by default", name)
		}
	}
	if _, found := catalog["postgresql@17"]; found {
		t.Error("PostgreSQL should not be in the catalog")
	}
}
