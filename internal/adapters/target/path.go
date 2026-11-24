package target

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

var (
	errNotDirectory    = errors.New("path is not a directory")
	errDanglingSymlink = errors.New("path contains a dangling symlink")
)

func canonicalDirectory(value string) (string, error) {
	absolute, err := filepath.Abs(value)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errNotDirectory
	}
	return toSlash(resolved), nil
}

func canonicalPath(candidate string) (string, bool, error) {
	absolute, err := filepath.Abs(candidate)
	if err != nil {
		return "", false, err
	}
	absolute = filepath.Clean(absolute)

	resolved, err := filepath.EvalSymlinks(absolute)
	if err == nil {
		return toSlash(resolved), true, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return "", false, err
	}
	if info, lstatErr := os.Lstat(absolute); lstatErr == nil {
		if info.Mode()&fs.ModeSymlink != 0 {
			return "", false, errDanglingSymlink
		}
		return "", false, err
	} else if !errors.Is(lstatErr, fs.ErrNotExist) {
		return "", false, lstatErr
	}

	current := absolute
	for {
		parent := filepath.Dir(current)
		if parent == current {
			return "", false, err
		}
		current = parent
		resolvedParent, resolveErr := filepath.EvalSymlinks(current)
		if resolveErr == nil {
			suffix, relErr := filepath.Rel(current, absolute)
			if relErr != nil {
				return "", false, relErr
			}
			return toSlash(filepath.Join(resolvedParent, suffix)), false, nil
		}
		if !errors.Is(resolveErr, fs.ErrNotExist) {
			return "", false, resolveErr
		}
		if info, lstatErr := os.Lstat(current); lstatErr == nil && info.Mode()&fs.ModeSymlink != 0 {
			return "", false, errDanglingSymlink
		}
	}
}

func contains(root, value string) bool {
	relative, err := filepath.Rel(root, value)
	if err != nil || filepath.IsAbs(relative) {
		return false
	}
	relative = filepath.ToSlash(relative)
	return relative == "." || (relative != ".." && !strings.HasPrefix(relative, "../"))
}

func relativePath(root, value string) (string, bool) {
	relative, err := filepath.Rel(root, value)
	if err != nil {
		return "", false
	}
	relative = filepath.ToSlash(relative)
	if relative == "." || relative == ".." || path.IsAbs(relative) ||
		strings.HasPrefix(relative, "../") {
		return "", false
	}
	return relative, true
}

func toSlash(value string) string {
	return filepath.ToSlash(filepath.Clean(value))
}
