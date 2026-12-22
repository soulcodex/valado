package goadapter

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

var errOutsideRoot = errors.New("path resolves outside the repository root")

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

func relativeLogicalPath(root, value string) (domainpolicy.LogicalPath, error) {
	if !within(root, value) {
		return domainpolicy.LogicalPath{}, errOutsideRoot
	}
	relative, err := filepath.Rel(root, value)
	if err != nil {
		return domainpolicy.LogicalPath{}, err
	}
	relative = filepath.ToSlash(relative)
	if relative == "." {
		return domainpolicy.NewRootLogicalPath(), nil
	}
	logical, err := domainpolicy.NewLogicalPath(relative)
	if err != nil {
		return domainpolicy.LogicalPath{}, err
	}
	return logical, nil
}
