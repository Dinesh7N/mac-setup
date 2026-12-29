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
		err := UseMise(ctx, false, fmt.Sprintf("%s@%s", rt.Name, rt.Version))
		if err != nil {
			return fmt.Errorf("failed to install %s: %w", rt.Name, err)
		}
	}
	return nil
}

func UseMise(ctx context.Context, verbose bool, tool string) error {
	if os.Getenv("MISE_GLOBAL_CONFIG_FILE") != "" {
		return fmt.Errorf("MISE_GLOBAL_CONFIG_FILE disables mise config fragments")
	}
	dir := os.Getenv("MISE_CONFIG_DIR")
	if dir == "" {
		dir = os.Getenv("XDG_CONFIG_HOME")
		if dir == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return err
			}
			dir = filepath.Join(home, ".config")
		}
		dir = filepath.Join(dir, "mise")
	}
	dir = filepath.Join(dir, "conf.d")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	res, err := utils.Run(ctx, verbose, 0, "mise", "use", "--path", filepath.Join(dir, "macsetup.toml"), tool)
	if err != nil {
		return fmt.Errorf("mise use %s: %w: %s", tool, err, res.Stderr)
	}
	return nil
}
