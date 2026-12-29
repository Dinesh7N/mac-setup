package installer

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallSkills(t *testing.T) {
	home, source := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	dest := filepath.Join(home, ".agents", "skills")
	for _, name := range []string{"fresh", "existing", "broken", "not-a-skill"} {
		dir := filepath.Join(source, name)
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if name != "not-a-skill" {
			if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(name), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	var output bytes.Buffer
	if err := InstallSkills(source, true, &output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), `Would link "fresh"`) {
		t.Fatalf("unexpected preview: %s", &output)
	}
	if _, err := os.Lstat(filepath.Dir(dest)); !os.IsNotExist(err) {
		t.Fatalf("dry run should not create a destination: %v", err)
	}

	if err := os.MkdirAll(filepath.Join(dest, "existing"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("missing", filepath.Join(dest, "broken")); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := InstallSkills(source, false, &output); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(filepath.Join(dest, "fresh", "SKILL.md"))
	if err != nil || string(got) != "fresh" {
		t.Fatalf("linked skill is unreadable: %q, %v", got, err)
	}
	if got, err := os.Readlink(filepath.Join(dest, "broken")); err != nil || got != "missing" {
		t.Fatalf("existing symlink was changed: %q, %v", got, err)
	}
	if info, err := os.Lstat(filepath.Join(dest, "existing")); err != nil || !info.IsDir() {
		t.Fatalf("existing directory was changed: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(dest, "not-a-skill")); !os.IsNotExist(err) {
		t.Fatalf("unexpected link for a directory without SKILL.md: %v", err)
	}
}
