package installer

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"macsetup/internal/config"
)

func TestMiseExecutableWithoutHomebrewOnPath(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if got := brewBin("mise"); got != "/opt/homebrew/bin/mise" {
		t.Fatalf("got %q, want Homebrew's mise path", got)
	}
}

func TestUseMise(t *testing.T) {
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
	t.Setenv("MISE_TEST_LOG", log)
	target := filepath.Join(dir, "mise", "conf.d", "macsetup.toml")
	for _, tc := range []struct {
		name, global, want string
		reinstall          bool
	}{
		{name: "managed fragment", want: "use\n--path\n" + target + "\npi\n"},
		{name: "explicit reinstall", reinstall: true, want: "use\n--path\n" + target + "\n--force\npi\n"},
		{name: "custom global config", global: filepath.Join(dir, "custom.toml"), want: "use\n--global\npi\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("MISE_GLOBAL_CONFIG_FILE", tc.global)
			if err := UseMise(context.Background(), false, "pi", tc.reinstall); err != nil {
				t.Fatal(err)
			}
			args, err := os.ReadFile(log)
			if err != nil {
				t.Fatal(err)
			}
			if string(args) != tc.want {
				t.Fatalf("got %q, want %q", args, tc.want)
			}
		})
	}
}

func TestMisePackagesExcludedFromBrew(t *testing.T) {
	expected := map[string]string{
		"claude-code":     "aqua:anthropics/claude-code",
		"codex":           "npm:@openai/codex",
		"opencode":        "github:anomalyco/opencode",
		"pi-coding-agent": "npm:@earendil-works/pi-coding-agent",
		"gopls":           "go:golang.org/x/tools/gopls",
		"helm":            "aqua:helm/helm",
		"k3d":             "aqua:k3d-io/k3d",
		"kubernetes-cli":  "aqua:kubernetes/kubernetes/kubectl",
		"pre-commit":      "aqua:pre-commit/pre-commit",
		"grype":           "aqua:anchore/grype",
	}
	packages := config.AllPackages()
	_, formulas, casks := splitBrewPackages(packages)
	for _, pkg := range append(formulas, casks...) {
		if _, ok := expected[pkg.Name]; ok {
			t.Errorf("%s still uses Homebrew", pkg.Name)
		}
	}
	found := map[string]string{}
	for _, pkg := range packages {
		if pkg.Type == config.TypeMise {
			found[pkg.Name] = pkg.MiseName
		}
	}
	for name, tool := range expected {
		if found[name] != tool {
			t.Errorf("%s: got mise name %q, want %q", name, found[name], tool)
		}
	}
}

func TestScanMiseAliases(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	if err := os.WriteFile(filepath.Join(bin, "brew"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	script := `#!/bin/sh
printf '%s\n' '{"claude":[{"installed":true}],"pi":[{"installed":true}],"kubectl":[{"installed":true}],"helm":[{"installed":false}]}'
`
	if err := os.WriteFile(filepath.Join(bin, "mise"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	installed, err := ScanInstalledPackages(context.Background(), config.AllPackages())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"claude-code", "pi-coding-agent", "kubernetes-cli"} {
		if !installed[name] {
			t.Errorf("%s should be detected through its mise alias", name)
		}
	}
	for _, name := range []string{"claude", "helm"} {
		if installed[name] {
			t.Errorf("%s should not be marked installed", name)
		}
	}
}
