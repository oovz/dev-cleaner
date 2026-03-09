package pip

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/oovz/dev-cleaner/pkg/models"
)

type Scanner struct{}

func (s *Scanner) Name() string { return "pip" }

func (s *Scanner) Scan() ([]models.Package, error) {
	var pkgs []models.Package
	seen := make(map[string]bool)

	// Option 1: Use pip list --format=json (very reliable)
	out, err := exec.Command("pip", "list", "--format=json").Output()
	if err == nil {
		var pipPkgs []struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		}
		if json.Unmarshal(out, &pipPkgs) == nil {
			for _, p := range pipPkgs {
				if p.Name == "pip" || p.Name == "setuptools" || p.Name == "wheel" {
					continue
				}
				pkgKey := p.Name + "@Managed by pip"
				if !seen[pkgKey] {
					seen[pkgKey] = true
					pkgs = append(pkgs, models.Package{
						Manager: s.Name(),
						Name:    p.Name,
						Version: p.Version,
						Path:    "Managed by pip",
					})
				}
			}
		}
	}

	// Option 2: Scan common Windows locations
	searchPaths := []string{}
	localAppData, _ := os.UserCacheDir() // %LOCALAPPDATA%
	appData, _ := os.UserConfigDir()     // %APPDATA%
	userProfile, _ := os.UserHomeDir()   // %USERPROFILE%

	if localAppData != "" {
		searchPaths = append(searchPaths, filepath.Join(localAppData, "Programs", "Python"))
	}
	if appData != "" {
		searchPaths = append(searchPaths, filepath.Join(appData, "Python"))
	}
	if userProfile != "" {
		searchPaths = append(searchPaths, filepath.Join(userProfile, ".local", "lib"))
		searchPaths = append(searchPaths, filepath.Join(userProfile, "AppData", "Roaming", "Python"))
	}

	systemDrive := os.Getenv("SystemDrive")
	if systemDrive == "" {
		systemDrive = "C:"
	}
	searchPaths = append(searchPaths, filepath.Join(systemDrive, "\\")) // To find C:\Python3X

	for _, baseDir := range searchPaths {
		entries, err := os.ReadDir(baseDir)
		if err != nil {
			continue
		}

		for _, e := range entries {
			name := e.Name()
			if !e.IsDir() || !strings.HasPrefix(strings.ToLower(name), "python") {
				continue
			}

			// Usually Lib/site-packages or site-packages
			sitePkgs := []string{
				filepath.Join(baseDir, name, "Lib", "site-packages"),
				filepath.Join(baseDir, name, "site-packages"),
			}

			for _, sp := range sitePkgs {
				spEntries, err := os.ReadDir(sp)
				if err != nil {
					continue
				}

				for _, spe := range spEntries {
					speName := spe.Name()
					if !spe.IsDir() || !strings.HasSuffix(speName, ".dist-info") {
						continue
					}

					// Dist-info format: package_name-version.dist-info
					parts := strings.SplitN(speName[:len(speName)-10], "-", 2)
					pkgName := parts[0]
					version := "unknown"
					if len(parts) > 1 {
						version = parts[1]
					}

					if pkgName == "pip" || pkgName == "setuptools" || pkgName == "wheel" {
						continue
					}

					pkgKey := pkgName + "@" + filepath.Join(sp, speName)
					if !seen[pkgKey] {
						seen[pkgKey] = true
						pkgs = append(pkgs, models.Package{
							Manager: s.Name(),
							Name:    pkgName,
							Version: version,
							Path:    filepath.Join(sp, speName),
						})
					}
				}
			}
		}
	}

	return pkgs, nil
}

func (s *Scanner) Uninstall(pkg models.Package) error {
	cmd := exec.Command("pip", "uninstall", "-y", pkg.Name)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
