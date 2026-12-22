package gitrevision

import (
	"bytes"
	"context"

	applicationchangeguard "github.com/soulcodex/valado/internal/application/changeguard"
)

func parseTreeRecords(output []byte) ([]treeEntry, error) {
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

func materializeTreeClosure(
	ctx context.Context,
	workspace workspace,
	source gitPaths,
	private privateRepo,
	root string,
) error {
	visited := make(map[string]bool)
	var visit func(string) error
	visit = func(oid string) error {
		if visited[oid] {
			return nil
		}
		visited[oid] = true
		if !private.hasObject(ctx, oid) {
			content, err := sourceTree(ctx, workspace, source, oid)
			if err != nil {
				return err
			}
			written, err := private.writeObject(ctx, "tree", content)
			if err != nil {
				return err
			}
			if written != oid {
				return applicationchangeguard.ErrSnapshotUnsafe
			}
		}
		entries, err := private.listTree(ctx, oid)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			switch entry.kind {
			case "tree":
				if err := visit(entry.oid); err != nil {
					return err
				}
			case "blob":
				if !private.hasObject(ctx, entry.oid) {
					return applicationchangeguard.ErrSnapshotMissing
				}
			default:
				return applicationchangeguard.ErrSnapshotUnsupported
			}
		}
		return nil
	}
	return visit(root)
}

func sourceTree(
	ctx context.Context,
	workspace workspace,
	source gitPaths,
	oid string,
) ([]byte, error) {
	environment := source.sourceEnvironment(workspace)
	output, code, err := runGit(ctx, source.worktree, environment, nil,
		append(gitSafetyOptions, "--no-optional-locks", "cat-file", "tree", oid)...)
	if err != nil || code != 0 {
		return nil, applicationchangeguard.ErrSnapshotMissing
	}
	return output, nil
}

func compareIndexWithTree(index []applicationchangeguard.SnapshotFile, tree []treeEntry) error {
	indexByPath := make(map[string]applicationchangeguard.SnapshotFile, len(index))
	for _, file := range index {
		indexByPath[file.Path] = file
	}
	treeByPath := make(map[string]treeEntry, len(tree))
	for _, entry := range tree {
		treeByPath[entry.path] = entry
	}
	if len(indexByPath) != len(treeByPath) {
		return applicationchangeguard.ErrSnapshotUnsafe
	}
	for path, file := range indexByPath {
		entry, exists := treeByPath[path]
		if !exists || entry.kind != "blob" || entry.mode != file.Mode || entry.oid != file.OID {
			return applicationchangeguard.ErrSnapshotUnsafe
		}
	}
	return nil
}
