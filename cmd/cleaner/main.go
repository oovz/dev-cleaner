package main

import (
	"fmt"
	"os"

	"github.com/AlecAivazis/survey/v2"
	"github.com/oovz/dev-cleaner/pkg/models"
	"github.com/oovz/dev-cleaner/pkg/scanners"
	"github.com/oovz/dev-cleaner/pkg/scanners/conda"
	"github.com/oovz/dev-cleaner/pkg/scanners/npm"
	"github.com/oovz/dev-cleaner/pkg/scanners/pip"
	"github.com/oovz/dev-cleaner/pkg/scanners/pnpm"
	"github.com/oovz/dev-cleaner/pkg/scanners/yarn"
)

func main() {
	allScanners := []scanners.Scanner{
		&npm.Scanner{},
		&pnpm.Scanner{},
		&yarn.Scanner{},
		&pip.Scanner{},
		&conda.Scanner{},
	}

	fmt.Println("Scanning for globally installed packages (this may take a few seconds)...")

	var allPackages []models.Package
	var packageOptions []string
	packageMap := make(map[string]models.Package)

	// Scan each package manager
	for _, s := range allScanners {
		pkgs, err := s.Scan()
		if err != nil {
			fmt.Printf("Error scanning %s: %v\n", s.Name(), err)
			continue
		}

		for _, p := range pkgs {
			allPackages = append(allPackages, p)

			pathHint := p.Path
			if len(pathHint) > 50 {
				pathHint = "..." + pathHint[len(pathHint)-47:]
			}
			label := fmt.Sprintf("[%s] %s (@%s) - %s", p.Manager, p.Name, p.Version, pathHint)

			packageOptions = append(packageOptions, label)
			packageMap[label] = p
		}
	}

	if len(packageOptions) == 0 {
		fmt.Println("No globally installed packages found.")
		return
	}

	fmt.Printf("Found %d globally installed packages.\n", len(packageOptions))

	var selectedLabels []string
	prompt := &survey.MultiSelect{
		Message:  "Select packages to uninstall (Use Space to select, Enter to confirm, ^C to quit):",
		Options:  packageOptions,
		PageSize: 15,
	}

	err := survey.AskOne(prompt, &selectedLabels)
	if err != nil {
		fmt.Printf("Canceled: %v\n", err)
		os.Exit(0)
	}

	if len(selectedLabels) == 0 {
		fmt.Println("No packages selected. Exiting.")
		return
	}

	fmt.Println("\nStarting uninstallation...")
	for _, label := range selectedLabels {
		p := packageMap[label]
		fmt.Printf("Uninstalling %s using %s...\n", p.Name, p.Manager)

		var targetScanner scanners.Scanner
		for _, s := range allScanners {
			if s.Name() == p.Manager {
				targetScanner = s
				break
			}
		}

		if targetScanner != nil {
			err := targetScanner.Uninstall(p)
			if err != nil {
				fmt.Printf(" [!] Failed to uninstall %s: %v\n", p.Name, err)
			} else {
				fmt.Printf(" [*] Successfully uninstalled %s.\n", p.Name)
			}
		}
	}

	fmt.Println("\nCleanup complete.")
}
