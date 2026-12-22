package gitrevision_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	adaptergitrevision "github.com/soulcodex/valado/internal/adapters/revision/git"
	applicationchangeguard "github.com/soulcodex/valado/internal/application/changeguard"
)

func TestSnapshotVerifierAcceptsUnchangedPair(t *testing.T) {
	root, base := nativeRepository(t)
	stageChange(t, root)
	pair := nativePair(t, root, base)
	require.NoError(t, pair.Verify())
}

func TestSnapshotVerifierRejectsOriginalIndexDrift(t *testing.T) {
	root, base := nativeRepository(t)
	stageChange(t, root)
	pair := nativePair(t, root, base)
	require.NoError(t, pair.Verify())

	writeFile(t, filepath.Join(root, "internal", "a", "second.go"), "package a\n")
	git(t, root, "add", "internal/a/second.go")
	require.ErrorIs(t, pair.Verify(), applicationchangeguard.ErrSnapshotUnsafe)
}

func TestSnapshotVerifierRejectsOriginalHEADDrift(t *testing.T) {
	root, base := nativeRepository(t)
	stageChange(t, root)
	pair := nativePair(t, root, base)
	require.NoError(t, pair.Verify())

	tree := git(t, root, "rev-parse", "HEAD^{tree}")
	advanced := git(t, root, "commit-tree", tree, "-p", "HEAD", "-m", "advance")
	git(t, root, "update-ref", "HEAD", advanced)
	require.ErrorIs(t, pair.Verify(), applicationchangeguard.ErrSnapshotUnsafe)
}

func TestSnapshotVerifierRejectsSharedIndexRemoval(t *testing.T) {
	root, base := nativeRepository(t)
	git(t, root, "update-index", "--split-index")
	stageChange(t, root)
	shared := sharedIndexes(t, root)
	require.NotEmpty(t, shared)
	pair := nativePair(t, root, base)
	require.NoError(t, pair.Verify())

	require.NoError(t, os.Remove(shared[0]))
	require.ErrorIs(t, pair.Verify(), applicationchangeguard.ErrSnapshotUnsafe)
}

func TestSnapshotVerifierRejectsSharedIndexChange(t *testing.T) {
	root, base := nativeRepository(t)
	git(t, root, "update-index", "--split-index")
	stageChange(t, root)
	shared := sharedIndexes(t, root)
	require.NotEmpty(t, shared)
	pair := nativePair(t, root, base)
	require.NoError(t, pair.Verify())

	require.NoError(t, os.WriteFile(shared[0], []byte("changed shared payload"), 0o600))
	require.ErrorIs(t, pair.Verify(), applicationchangeguard.ErrSnapshotUnsafe)
}

func TestCommittedSnapshotIgnoresCallerIndexEnvironment(t *testing.T) {
	root, base := nativeRepository(t)
	writeFile(t, filepath.Join(root, "internal", "a", "a.go"), "package a\n\nvar Candidate = true\n")
	git(t, root, "add", "internal/a/a.go")
	git(t, root, "commit", "-q", "-m", "candidate")
	candidate := git(t, root, "rev-parse", "HEAD")

	writeFile(t, filepath.Join(root, "internal", "a", "a.go"), "package a\n\nvar IndexOnly = true\n")
	git(t, root, "add", "internal/a/a.go")
	t.Setenv("GIT_INDEX_FILE", filepath.Join(root, ".git", "index"))

	pair, err := (adaptergitrevision.Snapshotter{}).Snapshots(context.Background(), applicationchangeguard.SnapshotRequest{
		Root:      root,
		Base:      base,
		Candidate: candidate,
	})
	require.NoError(t, err)
	if pair.Cleanup != nil {
		t.Cleanup(pair.Cleanup)
	}
	require.NoError(t, pair.Verify())

	content, err := os.ReadFile(filepath.Join(pair.Candidate.Directory, "internal", "a", "a.go"))
	require.NoError(t, err)
	require.Contains(t, string(content), "Candidate")
	require.NotContains(t, string(content), "IndexOnly")
}

func TestSnapshotVerifierRejectsMaterializedMutation(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*testing.T, applicationchangeguard.SnapshotPair)
	}{
		{
			name: "bytes",
			mutate: func(t *testing.T, pair applicationchangeguard.SnapshotPair) {
				target := filepath.Join(pair.Candidate.Directory, "internal", "a", "a.go")
				require.NoError(t, os.WriteFile(target, []byte("package a\n"), 0o644))
			},
		},
		{
			name: "mode",
			mutate: func(t *testing.T, pair applicationchangeguard.SnapshotPair) {
				target := filepath.Join(pair.Candidate.Directory, "internal", "a", "a.go")
				require.NoError(t, os.Chmod(target, 0o600))
			},
		},
		{
			name: "addition",
			mutate: func(t *testing.T, pair applicationchangeguard.SnapshotPair) {
				target := filepath.Join(pair.Candidate.Directory, "extra.go")
				require.NoError(t, os.WriteFile(target, []byte("package extra\n"), 0o644))
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root, base := nativeRepository(t)
			stageChange(t, root)
			pair := nativePair(t, root, base)
			require.NoError(t, pair.Verify())
			test.mutate(t, pair)
			require.ErrorIs(t, pair.Verify(), applicationchangeguard.ErrSnapshotUnsafe)
		})
	}
}

func nativeRepository(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	git(t, root, "init", "-q", "-b", "main")
	git(t, root, "config", "user.email", "native@example.com")
	git(t, root, "config", "user.name", "Native Test")
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/native\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "internal", "a", "a.go"), "package a\n")
	git(t, root, "add", "-A")
	git(t, root, "commit", "-q", "-m", "base")
	return root, git(t, root, "rev-parse", "HEAD")
}

func stageChange(t *testing.T, root string) {
	t.Helper()
	writeFile(t, filepath.Join(root, "internal", "a", "a.go"), "package a\n\nvar Changed = true\n")
	git(t, root, "add", "internal/a/a.go")
}

func nativePair(t *testing.T, root, base string) applicationchangeguard.SnapshotPair {
	t.Helper()
	pair, err := (adaptergitrevision.Snapshotter{}).Snapshots(context.Background(), applicationchangeguard.SnapshotRequest{
		Root:   root,
		Base:   base,
		Staged: true,
	})
	require.NoError(t, err)
	if pair.Cleanup != nil {
		t.Cleanup(pair.Cleanup)
	}
	return pair
}

func sharedIndexes(t *testing.T, root string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(root, ".git", "sharedindex.*"))
	require.NoError(t, err)
	return files
}

func git(t *testing.T, root string, args ...string) string {
	t.Helper()
	command := exec.CommandContext(t.Context(), "git", args...)
	command.Dir = root
	output, err := command.CombinedOutput()
	require.NoError(t, err, "git %v: %s", args, output)
	return strings.TrimSpace(string(output))
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
}
