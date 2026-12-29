package installer

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"macsetup/internal/utils"
)

type MiseRuntime struct {
	Name    string
	Version string
}

var defaultRuntimes = []MiseRuntime{
	{Name: "node", Version: "latest"},
	{Name: "python", Version: "latest"},
	{Name: "go", Version: "latest"},
}

func SetupMise(ctx context.Context) error {
	for _, rt := range defaultRuntimes {
		err := UseMise(ctx, false, fmt.Sprintf("%s@%s", rt.Name, rt.Version), false)
		if err != nil {
			return fmt.Errorf("failed to install %s: %w", rt.Name, err)
		}
	}
	return nil
}

func UseMise(ctx context.Context, verbose bool, tool string, reinstall bool) error {
	args := []string{"use", "--global"}
	if os.Getenv("MISE_GLOBAL_CONFIG_FILE") == "" {
		path, err := miseFragmentPath()
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		args = []string{"use", "--path", path}
	}
	if reinstall {
		args = append(args, "--force")
	}
	res, err := utils.Run(ctx, verbose, 0, brewBin("mise"), append(args, tool)...)
	if err != nil {
		return fmt.Errorf("mise use %s: %w: %s", tool, err, res.Stderr)
	}
	return nil
}

func miseFragmentPath() (string, error) {
	dir := os.Getenv("MISE_CONFIG_DIR")
	if dir == "" {
		dir = os.Getenv("XDG_CONFIG_HOME")
		if dir == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			dir = filepath.Join(home, ".config")
		}
		dir = filepath.Join(dir, "mise")
	}
	return filepath.Join(dir, "conf.d", "macsetup.toml"), nil
}
