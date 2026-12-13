package typescript

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"

	"golang.org/x/text/unicode/norm"
)

var errContainedEscape = errors.New("path escapes the selected root")

// containedTree resolves admitted logical names with the standard library
// before opening contained content through one pinned os.Root capability.
type containedTree struct {
	root *os.Root
	path string
}

func openContainedTree(directory string) (*containedTree, error) {
	canonical, err := filepath.EvalSymlinks(directory)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(canonical)
	if err != nil {
		return nil, err
	}
	return &containedTree{root: root, path: canonical}, nil
}

func (t *containedTree) close() error { return t.root.Close() }

func (t *containedTree) relative(logical string) (string, error) {
	resolved, err := filepath.EvalSymlinks(filepath.Join(t.path, filepath.FromSlash(logical)))
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(t.path, resolved)
	if err != nil || !filepath.IsLocal(relative) {
		return "", errContainedEscape
	}
	return relative, nil
}

func (t *containedTree) readFile(logical string, limit int64) ([]byte, error) {
	relative, err := t.relative(logical)
	if err != nil {
		return nil, err
	}
	info, err := t.root.Stat(filepath.FromSlash(relative))
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("file %q is not regular", logical)
	}
	file, err := t.root.Open(filepath.FromSlash(relative))
	if err != nil {
		return nil, err
	}
	opened, statErr := file.Stat()
	if statErr != nil {
		return nil, errors.Join(statErr, file.Close())
	}
	if !opened.Mode().IsRegular() {
		return nil, errors.Join(fmt.Errorf("file %q is not regular", logical), file.Close())
	}
	data, readErr := io.ReadAll(io.LimitReader(file, limit+1))
	closeErr := file.Close()
	if readErr != nil || closeErr != nil {
		return nil, errors.Join(readErr, closeErr)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("file %q exceeds the admitted size limit", logical)
	}
	return data, nil
}

func (t *containedTree) readDirectory(logical string) ([]collectorEntry, error) {
	relative, err := t.relative(logical)
	if err != nil {
		return nil, err
	}
	directory, err := t.root.Open(filepath.FromSlash(relative))
	if err != nil {
		return nil, err
	}
	read, readErr := directory.ReadDir(-1)
	closeErr := directory.Close()
	if readErr != nil || closeErr != nil {
		return nil, errors.Join(readErr, closeErr)
	}
	entries := make([]collectorEntry, 0, len(read))
	for _, entry := range read {
		entries = append(entries, collectorEntry{
			Name: norm.NFC.String(entry.Name()),
			Type: entryKind(entry),
		})
	}
	sort.Slice(entries, func(left, right int) bool { return entries[left].Name < entries[right].Name })
	return entries, nil
}

func (t *containedTree) missing(logical string) error {
	_, err := filepath.EvalSymlinks(filepath.Join(t.path, filepath.FromSlash(logical)))
	if err == nil {
		return fmt.Errorf("input %q is no longer missing", logical)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("recheck missing input %q: %w", logical, err)
	}
	var pathErr *fs.PathError
	if !errors.As(err, &pathErr) || !filepath.IsAbs(pathErr.Path) {
		return fmt.Errorf("recheck missing input %q: unexpected error shape", logical)
	}
	relative, err := filepath.Rel(t.path, pathErr.Path)
	if err != nil || relative == "." || !filepath.IsLocal(relative) {
		return fmt.Errorf("input %q escaped the selected root", logical)
	}
	if _, err := t.root.Stat(filepath.FromSlash(relative)); err == nil {
		return fmt.Errorf("input %q is no longer missing", logical)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("recheck missing input %q: %w", logical, err)
	}
	return nil
}

func (t *containedTree) linkTarget(logical string) (string, error) {
	parent := path.Dir(logical)
	parentRelative, err := t.relative(parent)
	if err != nil {
		return "", err
	}
	link := path.Base(logical)
	if parentRelative != "." {
		link = parentRelative + "/" + link
	}
	info, err := t.root.Lstat(filepath.FromSlash(link))
	if err != nil {
		return "", err
	}
	if info.Mode()&fs.ModeSymlink == 0 {
		return "", fmt.Errorf("input %q is not a symbolic link", logical)
	}
	value, err := t.root.Readlink(filepath.FromSlash(link))
	if err != nil {
		return "", err
	}
	target := filepath.Join(t.path, filepath.FromSlash(parentRelative), value)
	if filepath.IsAbs(value) {
		target = filepath.Clean(value)
	}
	relative, err := filepath.Rel(t.path, filepath.Clean(target))
	if err != nil || !filepath.IsLocal(relative) {
		return "", errContainedEscape
	}
	return norm.NFC.String(filepath.ToSlash(relative)), nil
}
