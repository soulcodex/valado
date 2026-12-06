package changeguard

import (
	"sort"
)

const maxRetainedPaths = 100

func snapshotMap(snapshot Snapshot) map[string]SnapshotFile {
	files := make(map[string]SnapshotFile, len(snapshot.Files))
	for _, file := range snapshot.Files {
		files[file.Path] = file
	}
	return files
}

func diffSnapshots(base, candidate Snapshot) []string {
	baseFiles := snapshotMap(base)
	candidateFiles := snapshotMap(candidate)
	changed := make([]string, 0)
	for path, before := range baseFiles {
		after, exists := candidateFiles[path]
		if !exists || before.Mode != after.Mode || before.OID != after.OID {
			changed = append(changed, path)
		}
	}
	for path := range candidateFiles {
		if _, exists := baseFiles[path]; !exists {
			changed = append(changed, path)
		}
	}
	sort.Strings(changed)
	return changed
}

func excludePolicy(changed []string, policyPath string) []string {
	other := make([]string, 0, len(changed))
	for _, path := range changed {
		if path != policyPath {
			other = append(other, path)
		}
	}
	return other
}

func boundPaths(paths []string) PathSet {
	retained := paths
	if len(retained) > maxRetainedPaths {
		retained = retained[:maxRetainedPaths]
	}
	return PathSet{
		Count:     len(paths),
		Truncated: len(paths) > len(retained),
		Paths:     append([]string{}, retained...),
	}
}
