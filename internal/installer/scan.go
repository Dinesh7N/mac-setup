package installer

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"macsetup/internal/config"
	"macsetup/internal/utils"
)

// ScanInstalledPackages returns a map of package names that are currently installed.
func ScanInstalledPackages(ctx context.Context, packages []config.Package) (map[string]bool, error) {
	installed := make(map[string]bool)

	// 1. Scan Brew Formulas and Casks (Bulk)
	if IsBrewInstalled(ctx, false) {
		brewCmd := GetBrewExecutable()
		// Get all formulas
		if out, err := utils.Run(ctx, false, 10*time.Second, brewCmd, "list", "--formula", "-1"); err == nil {
			for _, line := range strings.Split(out.Stdout, "\n") {
				if name := strings.TrimSpace(line); name != "" {
					installed["formula:"+name] = true
				}
			}
		}

		// Get all casks
		if out, err := utils.Run(ctx, false, 10*time.Second, brewCmd, "list", "--cask", "-1"); err == nil {
			for _, line := range strings.Split(out.Stdout, "\n") {
				if name := strings.TrimSpace(line); name != "" {
					installed["cask:"+name] = true
				}
			}
		}
	}

	miseInstalled := make(map[string][]struct {
		Installed bool `json:"installed"`
	})
	if out, err := utils.Run(ctx, false, 10*time.Second, "mise", "ls", "--installed", "--json"); err == nil {
		_ = json.Unmarshal([]byte(out.Stdout), &miseInstalled)
	}

	// 2. Check individual packages based on type
	for _, pkg := range packages {
		isInstalled := false

		switch pkg.Type {
		case config.TypeSystem:
			switch pkg.Name {
			case "Xcode CLI Tools":
				isInstalled = IsXcodeInstalled(ctx)
			case "Homebrew":
				isInstalled = IsBrewInstalled(ctx, false)
			}
		case config.TypeFormula:
			// Checked via bulk list, but we need to match the name.
			// Sometimes brew list name differs slightly, but usually it's exact.
			// We check the map we populated.
			if installed["formula:"+pkg.Name] {
				isInstalled = true
			}
		case config.TypeCask:
			if installed["cask:"+pkg.Name] {
				isInstalled = true
			}
		case config.TypeMise:
			isInstalled = installed["formula:"+pkg.Name] || installed["cask:"+pkg.Name]
			names := []string{pkg.MiseName, pkg.Name}
			if pkg.Name == "pi-coding-agent" {
				names = append(names, "pi")
			}
			for _, name := range names {
				for _, version := range miseInstalled[name] {
					isInstalled = isInstalled || version.Installed
				}
			}
		}

		if isInstalled {
			installed[pkg.Name] = true
		}
	}

	return installed, nil
}
