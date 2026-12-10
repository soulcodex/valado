package typescript

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
)

func rejectSubjectOverlap(roots []string, candidates ...string) error {
	absoluteRoots, resolvedRoots, err := resolveSubjectRoots(roots)
	if err != nil {
		return err
	}
	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		absolute, err := filepath.Abs(candidate)
		if err != nil {
			return fmt.Errorf("typescript installed component path is unavailable")
		}
		absolute = filepath.Clean(absolute)
		if withinAnyRoot(absoluteRoots, absolute) || withinAnyRoot(resolvedRoots, absolute) {
			return fmt.Errorf("typescript installed component overlaps the analyzed subject")
		}
		resolved, err := filepath.EvalSymlinks(absolute)
		switch {
		case err == nil:
			if withinAnyRoot(absoluteRoots, resolved) || withinAnyRoot(resolvedRoots, resolved) {
				return fmt.Errorf("typescript installed component overlaps the analyzed subject")
			}
		case errors.Is(err, fs.ErrNotExist):
		default:
			return fmt.Errorf("typescript installed component path is unavailable")
		}
	}
	return nil
}

func resolveSubjectRoots(roots []string) ([]string, []string, error) {
	absolute := make([]string, 0, len(roots))
	resolved := make([]string, 0, len(roots))
	for _, root := range roots {
		if root == "" {
			continue
		}
		value, err := filepath.Abs(root)
		if err != nil {
			return nil, nil, fmt.Errorf("analyzed subject root is unavailable")
		}
		value = filepath.Clean(value)
		absolute = append(absolute, value)
		canonical, err := filepath.EvalSymlinks(value)
		if err != nil {
			return nil, nil, fmt.Errorf("analyzed subject root is unavailable")
		}
		resolved = append(resolved, filepath.Clean(canonical))
	}
	return absolute, resolved, nil
}

func withinAnyRoot(roots []string, path string) bool {
	for _, root := range roots {
		if withinRoot(root, path) {
			return true
		}
	}
	return false
}

func withinRoot(root, path string) bool {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return relative == "." || filepath.IsLocal(relative)
}
