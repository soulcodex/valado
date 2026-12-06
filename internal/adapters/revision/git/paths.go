package gitrevision

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

var errUnsafePath = errors.New("unsafe repository path")

const (
	gitModeFile       = "100644"
	gitModeExecutable = "100755"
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
		return "", fmt.Errorf("path is not a directory")
	}
	return filepath.ToSlash(resolved), nil
}

func safeGitPath(value string) error {
	if value == "" || path.IsAbs(value) || strings.ContainsAny(value, "\x00\r\n\t\\") {
		return errUnsafePath
	}
	if value != path.Clean(value) {
		return errUnsafePath
	}
	for _, segment := range strings.Split(value, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return errUnsafePath
		}
		if strings.EqualFold(segment, ".git") {
			return errUnsafePath
		}
	}
	return nil
}

func regularMode(mode string) (os.FileMode, error) {
	switch mode {
	case gitModeFile:
		return 0o644, nil
	case gitModeExecutable:
		return 0o755, nil
	default:
		return 0, errUnsafePath
	}
}

func canonicalContained(directory, value string) (string, error) {
	absolute := value
	if !filepath.IsAbs(absolute) {
		absolute = filepath.Join(directory, filepath.FromSlash(value))
	}
	resolved, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return "", err
	}
	resolved = filepath.ToSlash(resolved)
	relative, err := filepath.Rel(directory, resolved)
	if err != nil || filepath.IsAbs(relative) {
		return "", errUnsafePath
	}
	relative = filepath.ToSlash(relative)
	if relative == ".." || strings.HasPrefix(relative, "../") {
		return "", errUnsafePath
	}
	info, err := os.Lstat(resolved)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Mode()&fs.ModeSymlink != 0 {
		return "", errUnsafePath
	}
	return resolved, nil
}
