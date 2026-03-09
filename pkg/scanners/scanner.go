package scanners

import "github.com/oovz/dev-cleaner/pkg/models"

// Scanner defines how to find and uninstall packages for a specific package manager
type Scanner interface {
	Name() string
	Scan() ([]models.Package, error)
	Uninstall(pkg models.Package) error
}
