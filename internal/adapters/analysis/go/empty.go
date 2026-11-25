package goadapter

import (
	"context"
	"errors"
	"os"
	"path"
	"path/filepath"
)

var (
	errRepositoryRootReplaced = errors.New("repository root changed while opening it")
	errDirectoryReplaced      = errors.New("directory changed while opening it")
)

func openRepositoryRoot(root string) (*os.Root, error) {
	parentPath := filepath.Dir(root)
	if parentPath == root {
		return os.OpenRoot(root)
	}
	parent, err := os.OpenRoot(parentPath)
	if err != nil {
		return nil, err
	}
	base := filepath.Base(root)
	info, err := parent.Lstat(base)
	if err != nil {
		return nil, errors.Join(err, parent.Close())
	}
	if !info.IsDir() {
		return nil, errors.Join(errRepositoryRootReplaced, parent.Close())
	}
	opened, err := parent.OpenRoot(base)
	if err != nil {
		return nil, errors.Join(err, parent.Close())
	}
	openedInfo, err := opened.Stat(".")
	if err != nil {
		return nil, errors.Join(err, opened.Close(), parent.Close())
	}
	if !os.SameFile(info, openedInfo) {
		return nil, errors.Join(errRepositoryRootReplaced, opened.Close(), parent.Close())
	}
	if err := parent.Close(); err != nil {
		return nil, errors.Join(err, opened.Close())
	}
	return opened, nil
}

func openVerifiedDirectory(parent *os.Root, name string, info os.FileInfo) (*os.Root, error) {
	child, err := parent.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	childInfo, err := child.Stat(".")
	if err != nil {
		return nil, errors.Join(err, child.Close())
	}
	if !os.SameFile(info, childInfo) {
		return nil, errors.Join(errDirectoryReplaced, child.Close())
	}
	return child, nil
}

// emptyRepository reports whether the root contains only empty directories,
// the selected policy file, and root Git metadata. The walk uses pinned
// directory handles so symlinks and concurrent path replacement cannot turn
// contained or external content into a false-empty result.
func emptyRepository(ctx context.Context, root, config string) (bool, error) {
	rootHandle, err := openRepositoryRoot(root)
	if err != nil {
		return false, err
	}
	empty, inspectErr := emptyDirectory(ctx, rootHandle, "", config)
	closeErr := rootHandle.Close()
	return empty, errors.Join(inspectErr, closeErr)
}

func emptyDirectory(ctx context.Context, directory *os.Root, prefix, config string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	entriesFile, err := directory.Open(".")
	if err != nil {
		return false, err
	}
	entries, readErr := entriesFile.ReadDir(-1)
	closeErr := entriesFile.Close()
	if readErr != nil || closeErr != nil {
		return false, errors.Join(readErr, closeErr)
	}
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		name := entry.Name()
		info, err := entry.Info()
		if err != nil {
			return false, err
		}
		if prefix == "" && name == ".git" {
			if info.IsDir() || info.Mode().IsRegular() {
				continue
			}
			return false, nil
		}
		relative := path.Join(prefix, name)
		if relative == config && info.Mode().IsRegular() {
			continue
		}
		if !info.IsDir() {
			return false, nil
		}
		child, err := openVerifiedDirectory(directory, name, info)
		if err != nil {
			return false, err
		}
		empty, inspectErr := emptyDirectory(ctx, child, relative, config)
		closeErr := child.Close()
		if inspectErr != nil || closeErr != nil {
			return false, errors.Join(inspectErr, closeErr)
		}
		if !empty {
			return false, nil
		}
	}
	return true, nil
}
