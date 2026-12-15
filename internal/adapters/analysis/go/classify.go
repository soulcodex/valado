package goadapter

import (
	"fmt"
	"path/filepath"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

// packageIdentity is the adapter's normalized view of go/packages metadata.
// The canonical directory drives containment, while the lexical directory preserves
// vendor provenance so a symlinked vendor package cannot be reclassified after
// its target escapes the repository root.
type packageIdentity struct {
	path             string
	lexicalDirectory string
	directory        string
	modulePath       string
	moduleMain       bool
	moduleDir        string
	replaceLocal     bool
	replaceDir       string
	moduleErr        bool
	replaceErr       bool
}

func classifyIdentity(
	identity packageIdentity,
	root string,
	toolchainSource string,
) (domainanalysis.Dependency, error) {
	if identity.path == "" {
		return domainanalysis.Dependency{}, fmt.Errorf("package path is missing")
	}
	if identity.moduleErr || identity.replaceErr {
		return domainanalysis.Dependency{}, fmt.Errorf("package module metadata is incomplete")
	}
	if identity.directory == "" {
		return domainanalysis.Dependency{}, fmt.Errorf("package directory is missing")
	}

	vendorRoot := filepath.Join(root, "vendor")
	if identity.lexicalDirectory != "" && within(vendorRoot, identity.lexicalDirectory) {
		if !within(root, identity.directory) {
			return domainanalysis.Dependency{}, fmt.Errorf("vendored package resolves outside the repository root")
		}
		return newDependency(identity.path, domainanalysis.DependencyExternal)
	}
	if within(vendorRoot, identity.directory) {
		return newDependency(identity.path, domainanalysis.DependencyExternal)
	}

	switch {
	case identity.moduleMain:
		if identity.moduleDir == "" ||
			!within(root, identity.moduleDir) ||
			!within(root, identity.directory) {
			return domainanalysis.Dependency{}, fmt.Errorf("main module package is not contained by the root")
		}
		return newDependency(identity.path, domainanalysis.DependencyProject)
	case identity.replaceLocal:
		if identity.replaceDir == "" ||
			!within(root, identity.replaceDir) ||
			!within(root, identity.directory) {
			return domainanalysis.Dependency{}, fmt.Errorf("local replacement package is not contained by the root")
		}
		return newDependency(identity.path, domainanalysis.DependencyProject)
	case identity.modulePath != "":
		return newDependency(identity.path, domainanalysis.DependencyExternal)
	case within(toolchainSource, identity.directory):
		return newDependency(identity.path, domainanalysis.DependencyStandardLibrary)
	default:
		return domainanalysis.Dependency{}, fmt.Errorf("package module metadata is ambiguous")
	}
}

func newDependency(id string, kind domainanalysis.DependencyKind) (domainanalysis.Dependency, error) {
	parsed, err := domainanalysis.NewDependencyID(id)
	if err != nil {
		return domainanalysis.Dependency{}, err
	}
	return domainanalysis.NewDependency(parsed, kind)
}
