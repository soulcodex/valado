package goadapter

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/soulcodex/valado/internal/domain/policy"
)

var (
	errOutsideRoot = errors.New("path resolves outside the repository root")
	errRootUnit    = errors.New("repository root cannot be represented as a logical source unit")
)

func canonicalPath(value string) (string, error) {
	if !filepath.IsAbs(value) {
		return "", fmt.Errorf("path is not absolute")
	}
	resolved, err := filepath.EvalSymlinks(filepath.Clean(value))
	if err != nil {
		return "", err
	}
	return filepath.Clean(resolved), nil
}

func within(root, value string) bool {
	relative, err := filepath.Rel(root, value)
	if err != nil || filepath.IsAbs(relative) {
		return false
	}
	return relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func lexicalWithin(root, value string) bool {
	return within(root, filepath.Clean(value))
}

func relativeLogicalPath(root, value string) (policy.LogicalPath, error) {
	if !within(root, value) {
		return policy.LogicalPath{}, errOutsideRoot
	}
	relative, err := filepath.Rel(root, value)
	if err != nil {
		return policy.LogicalPath{}, err
	}
	relative = filepath.ToSlash(relative)
	if relative == "." {
		return policy.LogicalPath{}, errRootUnit
	}
	logical, err := policy.NewLogicalPath(relative)
	if err != nil {
		return policy.LogicalPath{}, err
	}
	return logical, nil
}
