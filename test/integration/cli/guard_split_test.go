package cli_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGuardFullConeStagedIndexPasses(t *testing.T) {
	root, _ := guardRepository(t)
	writeFile(t, filepath.Join(root, "other", "data.txt"), "other\n")
	base := commitAll(t, root, "other directory")
	git(t, root, "sparse-checkout", "init", "--cone")
	git(t, root, "sparse-checkout", "set", "internal", "other")
	status, stdout, stderr := runGuard(t, root, base, "--staged")
	requireGuardPass(t, status, stdout, stderr, "implementation")
}

func TestGuardSplitIndexWithSharedPayloadPasses(t *testing.T) {
	root, base := guardRepository(t)
	git(t, root, "update-index", "--split-index")
	shared := sharedIndexFiles(t, root)
	require.NotEmpty(t, shared)
	status, stdout, stderr := runGuard(t, root, base, "--staged")
	requireGuardPass(t, status, stdout, stderr, "implementation")
}

func TestGuardSplitIndexMissingSharedPayloadIsRejected(t *testing.T) {
	root, base := guardRepository(t)
	git(t, root, "update-index", "--split-index")
	shared := sharedIndexFiles(t, root)
	require.NotEmpty(t, shared)
	backup := filepath.Join(t.TempDir(), filepath.Base(shared[0]))
	require.NoError(t, os.Rename(shared[0], backup))
	status, stdout, stderr := runGuard(t, root, base, "--staged")
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	result := decodeGuard(t, stdout)
	require.Equal(t, "incomplete", result.Result)
	require.Equal(t, "guard-snapshot-rejected", result.Findings[0].Code)
}

func TestGuardGenuineStagedEmptyFilePasses(t *testing.T) {
	root, base := guardRepository(t)
	writeFile(t, filepath.Join(root, "internal", "b", "empty.txt"), "")
	git(t, root, "add", "internal/b/empty.txt")
	status, stdout, stderr := runGuard(t, root, base, "--staged")
	result := requireGuardPass(t, status, stdout, stderr, "implementation")
	require.Contains(t, result.Paths.Paths, "internal/b/empty.txt")
}

func sharedIndexFiles(t *testing.T, root string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(root, ".git", "sharedindex.*"))
	require.NoError(t, err)
	return files
}
