package models

// Package represents a globally installed package.
type Package struct {
	Manager string
	Name    string
	Version string
	Path    string
}
