package conda

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/oovz/dev-cleaner/pkg/models"
)

type Scanner struct{}

func (s *Scanner) Name() string { return "conda" }

func (s *Scanner) Scan() ([]models.Package, error) {
	var res []models.Package
	seen := make(map[string]bool)

	// First just try the cli if conda is in path
	out, err := exec.Command("conda", "list", "--json", "-n", "base").Output()
	if err == nil {
		var pkgs []struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		}
		if json.Unmarshal(out, &pkgs) == nil {
			for _, p := range pkgs {
				if p.Name == "python" || p.Name == "conda" || p.Name == "pip" {
					continue
				}
				pkgKey := p.Name + "@Managed by conda (base environment)"
				if !seen[pkgKey] {
					seen[pkgKey] = true
					res = append(res, models.Package{
						Manager: s.Name(),
						Name:    p.Name,
						Version: p.Version,
						Path:    "Managed by conda (base environment)",
					})
				}
			}
		}
	}

	// Fallback to directory scan
	userProfile, _ := os.UserHomeDir()
	var searchPaths []string

	for _, sub := range []string{"anaconda3", "miniconda3"} {
		if userProfile != "" {
			searchPaths = append(searchPaths, filepath.Join(userProfile, sub))
			searchPaths = append(searchPaths, filepath.Join(userProfile, "AppData", "Local", "anaconda3"))
			searchPaths = append(searchPaths, filepath.Join(userProfile, "AppData", "Local", "miniconda3"))
		}
		// System wide locations
		systemDrive := os.Getenv("SystemDrive")
		if systemDrive == "" {
			systemDrive = "C:"
		}
		searchPaths = append(searchPaths, filepath.Join(systemDrive, "\\", "ProgramData", sub))
		searchPaths = append(searchPaths, filepath.Join(systemDrive, "\\", "tools", sub))
	}

	for _, condaBase := range searchPaths {
		pkgsDir := filepath.Join(condaBase, "pkgs")
		entries, err := os.ReadDir(pkgsDir)
		if err != nil {
			continue
		}

		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			name := e.Name()
			if name == "urls" || name == "urls.txt" || name == "cache" {
				continue
			}

			// Typically name-version-hash format
			parts := strings.Split(name, "-")
			if len(parts) >= 2 {
				pkgName := parts[0]
				version := parts[1]
				if pkgName == "python" || pkgName == "conda" || pkgName == "pip" {
					continue
				}
				pkgKey := pkgName + "@" + filepath.Join(pkgsDir, name)
				if !seen[pkgKey] {
					seen[pkgKey] = true
					res = append(res, models.Package{
						Manager: s.Name(),
						Name:    pkgName,
						Version: version,
						Path:    filepath.Join(pkgsDir, name),
					})
				}
			}
		}
	}

	return res, nil
}

func (s *Scanner) Uninstall(pkg models.Package) error {
	cmd := exec.Command("conda", "remove", "-n", "base", "-y", pkg.Name)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
