package goadapter

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

var errNotRegularFile = errors.New("path is not a regular file")

func containedPath(root, baseDirectory, value string) (string, error) {
	candidate := value
	if !filepath.IsAbs(candidate) {
		candidate = filepath.Join(baseDirectory, filepath.FromSlash(candidate))
	}
	candidate = filepath.Clean(candidate)
	if !lexicalWithin(root, candidate) {
		return "", errOutsideRoot
	}
	resolved, err := canonicalPath(candidate)
	if err != nil {
		return "", err
	}
	if !within(root, resolved) {
		return "", errOutsideRoot
	}
	return candidate, nil
}

func canonicalRegularFile(value string) (string, error) {
	resolved, err := canonicalPath(value)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errNotRegularFile
	}
	return resolved, nil
}

func pathExists(value string) (bool, error) {
	_, err := os.Lstat(value)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return false, err
}
