package policy

import (
	"fmt"
	"path"
	"strings"
	"unicode"
)

type RepositoryTarget struct {
	root       string
	config     string
	provenance LogicalPath
}

func NewRepositoryTarget(root, config, provenance string) (RepositoryTarget, error) {
	if err := validatePhysicalPath(root); err != nil {
		return RepositoryTarget{}, fmt.Errorf("repository root: %w", err)
	}
	if err := validatePhysicalPath(config); err != nil {
		return RepositoryTarget{}, fmt.Errorf("repository config: %w", err)
	}
	if config == root {
		return RepositoryTarget{}, fmt.Errorf("repository config must name a file below the root")
	}

	relative, ok := relativePhysicalPath(root, config)
	if !ok {
		return RepositoryTarget{}, fmt.Errorf("repository config must be inside the root")
	}
	safeProvenance, err := NewLogicalPath(provenance)
	if err != nil {
		return RepositoryTarget{}, fmt.Errorf("config provenance: %w", err)
	}
	if safeProvenance.String() != relative {
		return RepositoryTarget{}, fmt.Errorf("config provenance must match the repository-relative config path")
	}

	return RepositoryTarget{
		root:       root,
		config:     config,
		provenance: safeProvenance,
	}, nil
}

func (t RepositoryTarget) Root() string { return t.root }

func (t RepositoryTarget) Config() string { return t.config }

func (t RepositoryTarget) ConfigProvenance() LogicalPath { return t.provenance }

func (t RepositoryTarget) IsZero() bool { return t.root == "" && t.config == "" }

func validatePhysicalPath(value string) error {
	if value == "" {
		return fmt.Errorf("must not be empty")
	}
	if strings.ContainsRune(value, 0) {
		return fmt.Errorf("must not contain NUL")
	}
	for _, char := range value {
		if unicode.IsControl(char) {
			return fmt.Errorf("must not contain control characters")
		}
	}
	if !path.IsAbs(value) || hasDrivePrefix(value) {
		return fmt.Errorf("must be an absolute slash path")
	}
	if path.Clean(value) != value {
		return fmt.Errorf("must be canonical")
	}
	return nil
}

func relativePhysicalPath(root, config string) (string, bool) {
	if root == "/" {
		if config == "/" {
			return "", false
		}
		return strings.TrimPrefix(config, "/"), true
	}
	prefix := root + "/"
	if !strings.HasPrefix(config, prefix) {
		return "", false
	}
	return strings.TrimPrefix(config, prefix), true
}
