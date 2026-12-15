package collector

import (
	"context"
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

type EntryKind string

const (
	EntryFile      EntryKind = "file"
	EntryDirectory EntryKind = "directory"
	EntrySymlink   EntryKind = "symlink"
	EntryOther     EntryKind = "other"
)

// DirectoryEntry is one neutral, normalized directory observation.
type DirectoryEntry struct {
	Name string
	Kind EntryKind
}

// ContainedRoot resolves admitted logical names with the standard library
// before opening contained content through one pinned os.Root capability.
type ContainedRoot struct {
	root *os.Root
	path string
}

// OpenContainedRoot opens one held root at the canonical directory location.
func OpenContainedRoot(ctx context.Context, directory string) (*ContainedRoot, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	canonical, err := filepath.EvalSymlinks(directory)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(canonical)
	if err != nil {
		return nil, err
	}
	return &ContainedRoot{root: root, path: canonical}, nil
}

func (r *ContainedRoot) Close() error { return r.root.Close() }

func (r *ContainedRoot) relative(ctx context.Context, logical string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(filepath.Join(r.path, filepath.FromSlash(logical)))
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(r.path, resolved)
	if err != nil || !filepath.IsLocal(relative) {
		return "", errContainedEscape
	}
	return relative, nil
}

func (r *ContainedRoot) ReadFile(ctx context.Context, logical string, limit int64) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	relative, err := r.relative(ctx, logical)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	info, err := r.root.Stat(filepath.FromSlash(relative))
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("file %q is not regular", logical)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	file, err := r.root.Open(filepath.FromSlash(relative))
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, errors.Join(err, file.Close())
	}
	opened, statErr := file.Stat()
	if statErr != nil {
		return nil, errors.Join(statErr, file.Close())
	}
	if !opened.Mode().IsRegular() {
		return nil, errors.Join(fmt.Errorf("file %q is not regular", logical), file.Close())
	}
	data, readErr := readBounded(ctx, file, limit)
	closeErr := file.Close()
	if readErr != nil || closeErr != nil {
		return nil, errors.Join(readErr, closeErr)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("file %q exceeds the admitted size limit", logical)
	}
	return data, nil
}

func readBounded(ctx context.Context, file *os.File, limit int64) ([]byte, error) {
	data := make([]byte, 0, 512)
	buffer := make([]byte, 32*1024)
	remaining := limit + 1
	for remaining > 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		size := int64(len(buffer))
		if size > remaining {
			size = remaining
		}
		read, err := file.Read(buffer[:int(size)])
		data = append(data, buffer[:read]...)
		remaining -= int64(read)
		if errors.Is(err, io.EOF) {
			return data, nil
		}
		if err != nil {
			return nil, err
		}
	}
	return data, nil
}

func (r *ContainedRoot) ReadDirectory(ctx context.Context, logical string) ([]DirectoryEntry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	relative, err := r.relative(ctx, logical)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	directory, err := r.root.Open(filepath.FromSlash(relative))
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, errors.Join(err, directory.Close())
	}
	read, readErr := directory.ReadDir(-1)
	closeErr := directory.Close()
	if readErr != nil || closeErr != nil {
		return nil, errors.Join(readErr, closeErr)
	}
	entries := make([]DirectoryEntry, 0, len(read))
	for _, entry := range read {
		entries = append(entries, DirectoryEntry{
			Name: norm.NFC.String(entry.Name()),
			Kind: entryKind(entry),
		})
	}
	sort.Slice(entries, func(left, right int) bool { return entries[left].Name < entries[right].Name })
	return entries, nil
}

func entryKind(entry os.DirEntry) EntryKind {
	switch fileType := entry.Type(); {
	case fileType&os.ModeSymlink != 0:
		return EntrySymlink
	case fileType.IsDir():
		return EntryDirectory
	case fileType.IsRegular():
		return EntryFile
	default:
		return EntryOther
	}
}

func (r *ContainedRoot) VerifyMissing(ctx context.Context, logical string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	_, err := filepath.EvalSymlinks(filepath.Join(r.path, filepath.FromSlash(logical)))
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
	relative, err := filepath.Rel(r.path, pathErr.Path)
	if err != nil || relative == "." || !filepath.IsLocal(relative) {
		return fmt.Errorf("input %q escaped the selected root", logical)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, err := r.root.Stat(filepath.FromSlash(relative)); err == nil {
		return fmt.Errorf("input %q is no longer missing", logical)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("recheck missing input %q: %w", logical, err)
	}
	return nil
}

func (r *ContainedRoot) LinkTarget(ctx context.Context, logical string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	parent := path.Dir(logical)
	parentRelative, err := r.relative(ctx, parent)
	if err != nil {
		return "", err
	}
	link := path.Base(logical)
	if parentRelative != "." {
		link = parentRelative + "/" + link
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	info, err := r.root.Lstat(filepath.FromSlash(link))
	if err != nil {
		return "", err
	}
	if info.Mode()&fs.ModeSymlink == 0 {
		return "", fmt.Errorf("input %q is not a symbolic link", logical)
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	value, err := r.root.Readlink(filepath.FromSlash(link))
	if err != nil {
		return "", err
	}
	target := filepath.Join(r.path, filepath.FromSlash(parentRelative), value)
	if filepath.IsAbs(value) {
		target = filepath.Clean(value)
	}
	relative, err := filepath.Rel(r.path, filepath.Clean(target))
	if err != nil || !filepath.IsLocal(relative) {
		return "", errContainedEscape
	}
	return norm.NFC.String(filepath.ToSlash(relative)), nil
}
