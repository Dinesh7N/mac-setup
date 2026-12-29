package installer

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"macsetup/internal/utils"
)

// InstallSkills links skill directories from a trusted local checkout.
func InstallSkills(source string, dryRun bool, out io.Writer) error {
	if source == "" {
		return fmt.Errorf("skills source directory is required")
	}
	source, err := utils.ExpandHome(source)
	if err != nil {
		return err
	}
	source, err = filepath.Abs(source)
	if err != nil {
		return err
	}
	entries, err := os.ReadDir(source)
	if err != nil {
		return fmt.Errorf("read skills source: %w", err)
	}

	var skills []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		info, err := os.Lstat(filepath.Join(source, entry.Name(), "SKILL.md"))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if info.Mode().IsRegular() {
			skills = append(skills, entry.Name())
		}
	}
	if len(skills) == 0 {
		return fmt.Errorf("no skill directories containing SKILL.md in %q", source)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dest := filepath.Join(home, ".agents", "skills")
	if !dryRun {
		if err := os.MkdirAll(dest, 0o755); err != nil {
			return err
		}
	}
	for _, name := range skills {
		link := filepath.Join(dest, name)
		if dryRun {
			if _, err := os.Lstat(link); err == nil {
				_, _ = fmt.Fprintf(out, "Skipped %q: already exists\n", name)
			} else if errors.Is(err, os.ErrNotExist) {
				_, _ = fmt.Fprintf(out, "Would link %q\n", name)
			} else {
				return err
			}
			continue
		}
		err := os.Symlink(filepath.Join(source, name), link)
		if errors.Is(err, os.ErrExist) {
			_, _ = fmt.Fprintf(out, "Skipped %q: already exists\n", name)
		} else if err != nil {
			return err
		} else {
			_, _ = fmt.Fprintf(out, "Linked %q\n", name)
		}
	}
	return nil
}
