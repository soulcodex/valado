package gitrevision

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	applicationchangeguard "github.com/soulcodex/valado/internal/application/changeguard"
)

type treeEntry struct {
	mode string
	kind string
	oid  string
	path string
}

func materializeCommit(
	ctx context.Context,
	workspace workspace,
	paths gitPaths,
	commit, destination string,
) (applicationchangeguard.Snapshot, error) {
	tree, err := resolveTree(ctx, workspace, paths, commit)
	if err != nil {
		return applicationchangeguard.Snapshot{}, err
	}
	entries, err := listTree(ctx, workspace, paths, tree)
	if err != nil {
		return applicationchangeguard.Snapshot{}, err
	}
	if err := os.MkdirAll(destination, 0o755); err != nil {
		return applicationchangeguard.Snapshot{}, applicationchangeguard.ErrSnapshotUnavailable
	}
	files := make([]applicationchangeguard.SnapshotFile, 0, len(entries))
	for _, entry := range entries {
		if entry.kind != "blob" {
			return applicationchangeguard.Snapshot{}, applicationchangeguard.ErrSnapshotUnsupported
		}
		if err := safeGitPath(entry.path); err != nil {
			return applicationchangeguard.Snapshot{}, applicationchangeguard.ErrSnapshotUnsafe
		}
		permission, err := regularMode(entry.mode)
		if err != nil {
			return applicationchangeguard.Snapshot{}, applicationchangeguard.ErrSnapshotUnsupported
		}
		target, err := containedTarget(destination, entry.path)
		if err != nil {
			return applicationchangeguard.Snapshot{}, applicationchangeguard.ErrSnapshotUnsafe
		}
		if err := writeSourceBlob(ctx, workspace, paths, entry.oid, target, permission); err != nil {
			return applicationchangeguard.Snapshot{}, err
		}
		files = append(files, applicationchangeguard.SnapshotFile{
			Path: entry.path,
			Mode: entry.mode,
			OID:  entry.oid,
		})
	}
	return applicationchangeguard.Snapshot{Directory: destination, Files: files}, nil
}

func resolveTree(ctx context.Context, workspace workspace, paths gitPaths, commit string) (string, error) {
	environment := paths.sourceEnvironment(workspace)
	output, code, err := runGit(ctx, paths.worktree, environment, nil,
		append(gitSafetyOptions, "--no-optional-locks", "rev-parse", "--verify", "--end-of-options", commit+"^{tree}")...)
	if err != nil || code != 0 {
		return "", applicationchangeguard.ErrSnapshotMissing
	}
	tree := strings.TrimSpace(string(output))
	if tree == "" {
		return "", applicationchangeguard.ErrSnapshotMissing
	}
	return tree, nil
}

func listTree(
	ctx context.Context,
	workspace workspace,
	paths gitPaths,
	tree string,
) ([]treeEntry, error) {
	environment := paths.sourceEnvironment(workspace)
	output, code, err := runGit(ctx, paths.worktree, environment, nil,
		append(gitSafetyOptions, "--no-optional-locks", "ls-tree", "-r", "-z", "--full-tree", tree)...)
	if err != nil || code != 0 {
		return nil, applicationchangeguard.ErrSnapshotMissing
	}
	records := bytes.Split(output, []byte{0})
	entries := make([]treeEntry, 0, len(records))
	for _, record := range records {
		if len(record) == 0 {
			continue
		}
		entry, err := parseTreeEntry(record)
		if err != nil {
			return nil, applicationchangeguard.ErrSnapshotUnsupported
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func parseTreeEntry(record []byte) (treeEntry, error) {
	tab := bytes.IndexByte(record, '\t')
	if tab < 0 {
		return treeEntry{}, fmt.Errorf("tree entry is missing its path")
	}
	fields := strings.Fields(string(record[:tab]))
	if len(fields) != 3 {
		return treeEntry{}, fmt.Errorf("tree entry metadata is invalid")
	}
	return treeEntry{
		mode: fields[0],
		kind: fields[1],
		oid:  fields[2],
		path: string(record[tab+1:]),
	}, nil
}

func containedTarget(destination, relative string) (string, error) {
	target := filepath.Join(destination, filepath.FromSlash(relative))
	cleaned := filepath.Clean(target)
	parent, err := filepath.Rel(filepath.Clean(destination), cleaned)
	if err != nil || filepath.IsAbs(parent) || parent == ".." || strings.HasPrefix(parent, ".."+string(filepath.Separator)) {
		return "", errUnsafePath
	}
	return cleaned, nil
}

func writeSourceBlob(
	ctx context.Context,
	workspace workspace,
	paths gitPaths,
	oid, target string,
	permission os.FileMode,
) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return applicationchangeguard.ErrSnapshotUnavailable
	}
	file, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, permission)
	if err != nil {
		return applicationchangeguard.ErrSnapshotUnavailable
	}
	environment := paths.sourceEnvironment(workspace)
	code, runErr := runGitTo(ctx, paths.worktree, environment, file,
		append(gitSafetyOptions, "--no-optional-locks", "cat-file", "blob", oid)...)
	closeErr := file.Close()
	if runErr != nil || code != 0 || closeErr != nil {
		return applicationchangeguard.ErrSnapshotMissing
	}
	if err := os.Chmod(target, permission); err != nil {
		return applicationchangeguard.ErrSnapshotUnavailable
	}
	return verifySourceBlob(ctx, workspace, paths, oid, target)
}

func verifySourceBlob(
	ctx context.Context,
	workspace workspace,
	paths gitPaths,
	oid, target string,
) error {
	environment := paths.sourceEnvironment(workspace)
	output, code, err := runGit(ctx, paths.worktree, environment, nil,
		append(gitSafetyOptions, "--no-optional-locks", "hash-object", "--no-filters", target)...)
	if err != nil || code != 0 || strings.TrimSpace(string(output)) != oid {
		return applicationchangeguard.ErrSnapshotUnsafe
	}
	return nil
}

func verifyMaterialized(
	ctx context.Context,
	workspace workspace,
	paths gitPaths,
	snapshot applicationchangeguard.Snapshot,
) error {
	expected := make(map[string]applicationchangeguard.SnapshotFile, len(snapshot.Files))
	for _, file := range snapshot.Files {
		expected[file.Path] = file
	}
	seen := make(map[string]bool, len(expected))
	err := filepath.WalkDir(snapshot.Directory, func(value string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return applicationchangeguard.ErrSnapshotUnsafe
		}
		relative, err := filepath.Rel(snapshot.Directory, value)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		file, exists := expected[relative]
		if !exists {
			return applicationchangeguard.ErrSnapshotUnsafe
		}
		permission, err := regularMode(file.Mode)
		if err != nil {
			return applicationchangeguard.ErrSnapshotUnsupported
		}
		if info.Mode().Perm() != permission {
			return applicationchangeguard.ErrSnapshotUnsafe
		}
		environment := paths.sourceEnvironment(workspace)
		output, code, err := runGit(ctx, paths.worktree, environment, nil,
			append(gitSafetyOptions, "--no-optional-locks", "hash-object", "--no-filters", value)...)
		if err != nil || code != 0 || strings.TrimSpace(string(output)) != file.OID {
			return applicationchangeguard.ErrSnapshotUnsafe
		}
		seen[relative] = true
		return nil
	})
	if err != nil {
		return err
	}
	if len(seen) != len(expected) {
		return applicationchangeguard.ErrSnapshotUnsafe
	}
	return nil
}
