package installer

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"macsetup/internal/config"
)

func TestUseMiseUsesSeparateConfig(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "args")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$MISE_TEST_LOG\"\n"
	if err := os.WriteFile(filepath.Join(bin, "mise"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("MISE_CONFIG_DIR", filepath.Join(dir, "mise"))
	t.Setenv("MISE_GLOBAL_CONFIG_FILE", "")
	t.Setenv("MISE_TEST_LOG", log)
	if err := UseMise(context.Background(), false, "pi"); err != nil {
		t.Fatal(err)
	}
	args, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	want := "use\n--path\n" + filepath.Join(dir, "mise", "conf.d", "macsetup.toml") + "\npi\n"
	if string(args) != want {
		t.Fatalf("got %q, want %q", args, want)
	}
}

func TestMiseAgentsExcludedFromBrew(t *testing.T) {
	packages := config.AllPackages()
	_, formulas, casks := splitBrewPackages(packages)
	for _, pkg := range append(formulas, casks...) {
		switch pkg.Name {
		case "opencode", "claude-code", "codex", "pi-coding-agent":
			t.Errorf("%s still uses Homebrew", pkg.Name)
		}
	}
	found := map[string]string{}
	for _, pkg := range packages {
		if pkg.Type == config.TypeMise {
			found[pkg.Name] = pkg.MiseName
		}
	}
	for name, tool := range map[string]string{"opencode": "github:anomalyco/opencode", "claude-code": "aqua:anthropics/claude-code", "codex": "npm:@openai/codex", "pi-coding-agent": "npm:@earendil-works/pi-coding-agent"} {
		if found[name] != tool {
			t.Errorf("%s: got mise name %q, want %q", name, found[name], tool)
		}
	}
}

func TestUseMiseRejectsGlobalConfigOverride(t *testing.T) {
	t.Setenv("MISE_GLOBAL_CONFIG_FILE", "/custom/config.toml")
	if err := UseMise(context.Background(), false, "pi"); err == nil || !strings.Contains(err.Error(), "MISE_GLOBAL_CONFIG_FILE") {
		t.Fatalf("expected explicit error, got %v", err)
	}
}
