package npm

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/oovz/dev-cleaner/pkg/models"
)

type Scanner struct{}

func (s *Scanner) Name() string { return "npm" }

func (s *Scanner) Scan() ([]models.Package, error) {
	var searchPaths []string

	appData, err := os.UserConfigDir()
	if err == nil {
		searchPaths = append(searchPaths, filepath.Join(appData, "npm", "node_modules"))
	}

	userProfile, err := os.UserHomeDir()
	if err == nil {
		searchPaths = append(searchPaths, filepath.Join(userProfile, ".npm-global", "lib", "node_modules"))
		searchPaths = append(searchPaths, filepath.Join(userProfile, "AppData", "Roaming", "npm", "node_modules"))
	}

	progFiles := os.Getenv("ProgramFiles")
	if progFiles != "" {
		searchPaths = append(searchPaths, filepath.Join(progFiles, "nodejs", "node_modules"))
	}

	out, err := exec.Command("npm", "root", "-g").Output()
	if err == nil {
		cmdPath := strings.TrimSpace(string(out))
		if cmdPath != "" {
			searchPaths = append(searchPaths, cmdPath)
		}
	}

	var pkgs []models.Package
	seen := make(map[string]bool)

	for _, globalPath := range searchPaths {
		entries, err := os.ReadDir(globalPath)
		if err != nil {
			continue
		}

		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			name := e.Name()

			if strings.HasPrefix(name, "@") {
				scopePath := filepath.Join(globalPath, name)
				scopeEntries, err := os.ReadDir(scopePath)
				if err == nil {
					for _, se := range scopeEntries {
						if se.IsDir() {
							pkg := s.parsePackage(globalPath, name+"/"+se.Name())
							pkgKey := pkg.Name + "@" + pkg.Path
							if !seen[pkgKey] {
								seen[pkgKey] = true
								pkgs = append(pkgs, pkg)
							}
						}
					}
				}
				continue
			}

			pkg := s.parsePackage(globalPath, name)
			pkgKey := pkg.Name + "@" + pkg.Path
			if !seen[pkgKey] {
				seen[pkgKey] = true
				pkgs = append(pkgs, pkg)
			}
		}
	}

	return pkgs, nil
}

func (s *Scanner) parsePackage(globalPath, name string) models.Package {
	pkgPath := filepath.Join(globalPath, name)
	version := "unknown"

	pkgJsonPath := filepath.Join(pkgPath, "package.json")
	if data, err := os.ReadFile(pkgJsonPath); err == nil {
		var pj struct {
			Version string `json:"version"`
		}
		if json.Unmarshal(data, &pj) == nil {
			version = pj.Version
		}
	}

	return models.Package{
		Manager: s.Name(),
		Name:    name,
		Version: version,
		Path:    pkgPath,
	}
}

func (s *Scanner) Uninstall(pkg models.Package) error {
	cmd := exec.Command("npm", "uninstall", "-g", pkg.Name)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
