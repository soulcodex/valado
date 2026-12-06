package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGuardMissingBaseIsNonPass(t *testing.T) {
	root, base := guardRepository(t)
	status, stdout, stderr := runGuard(t, root, strings.Repeat("0", 40), "--candidate", base)
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	result := decodeGuard(t, stdout)
	require.Equal(t, "incomplete", result.Result)
	require.Equal(t, "unknown", result.Classification)
	require.False(t, result.TechnicalReady)
	require.Equal(t, "guard-snapshot-rejected", result.Findings[0].Code)
}

func TestGuardNonAncestorBaseIsNonPass(t *testing.T) {
	root, base := guardRepository(t)
	tree := git(t, root, "hash-object", "-t", "tree", "/dev/null")
	orphan := git(t, root, "commit-tree", tree, "-m", "orphan")
	status, stdout, stderr := runGuard(t, root, orphan, "--candidate", base)
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	result := decodeGuard(t, stdout)
	require.Equal(t, "incomplete", result.Result)
	require.Equal(t, "guard-snapshot-rejected", result.Findings[0].Code)
}

func TestGuardPackedSourceObjectsStillPass(t *testing.T) {
	root, base := guardRepository(t)
	writeFile(t, filepath.Join(root, "internal", "a", "a.go"),
		`package a

import "example.com/guard/internal/b"

func A() string { return b.B() + " packed" }
`)
	candidate := commitAll(t, root, "packed")
	git(t, root, "gc", "--aggressive", "--prune=now")
	status, stdout, stderr := runGuard(t, root, base, "--candidate", candidate)
	requireGuardPass(t, status, stdout, stderr, "implementation")
}

func TestGuardDeletedPolicyDoesNotPass(t *testing.T) {
	root, base := guardRepository(t)
	require.NoError(t, os.Remove(filepath.Join(root, "valado.yaml")))
	candidate := commitAll(t, root, "delete policy")
	status, stdout, stderr := runGuard(t, root, base, "--candidate", candidate)
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	result := decodeGuard(t, stdout)
	require.False(t, result.TechnicalReady)
	require.False(t, result.ProposalReviewable)
	require.Equal(t, "invalid-policy", result.Result)
}

func TestGuardSymlinkTreeEntryIsRejected(t *testing.T) {
	root, base := guardRepository(t)
	require.NoError(t, os.Symlink("internal/b/b.go", filepath.Join(root, "linked.go")))
	candidate := commitAll(t, root, "symlink")
	status, stdout, stderr := runGuard(t, root, base, "--candidate", candidate)
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	result := decodeGuard(t, stdout)
	require.Equal(t, "incomplete", result.Result)
	require.Equal(t, "guard-snapshot-rejected", result.Findings[0].Code)
}

func TestGuardSHA256RepositoryPasses(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init", "-q", "-b", "main", "--object-format=sha256")
	git(t, root, "config", "user.email", "guard@example.com")
	git(t, root, "config", "user.name", "Guard Test")
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/sha256\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "internal", "a", "a.go"),
		"package a\n\nimport \"example.com/sha256/internal/b\"\n\nfunc A() string { return b.B() }\n")
	writeFile(t, filepath.Join(root, "internal", "b", "b.go"), "package b\n\nfunc B() string { return \"b\" }\n")
	writeFile(t, filepath.Join(root, "valado.yaml"), guardManifest)
	base := commitAll(t, root, "base")
	writeFile(t, filepath.Join(root, "internal", "a", "a.go"),
		"package a\n\nimport \"example.com/sha256/internal/b\"\n\nfunc A() string { return b.B() + \"!\" }\n")
	candidate := commitAll(t, root, "candidate")
	status, stdout, stderr := runGuard(t, root, base, "--candidate", candidate)
	result := requireGuardPass(t, status, stdout, stderr, "implementation")
	require.Len(t, result.Base.OID, 64)
	require.Len(t, result.Candidate.OID, 64)
}

func TestGuardLinkedWorktreeUsesPerWorktreeIndex(t *testing.T) {
	root, base := guardRepository(t)
	linked := filepath.Join(t.TempDir(), "linked")
	git(t, root, "worktree", "add", "-q", "-b", "linked", linked)
	writeFile(t, filepath.Join(linked, "internal", "a", "a.go"),
		`package a

import "example.com/guard/internal/b"

func A() string { return b.B() + " linked" }
`)
	candidate := commitAll(t, linked, "linked change")
	status, stdout, stderr := runGuard(t, linked, base, "--candidate", candidate)
	requireGuardPass(t, status, stdout, stderr, "implementation")
	index := git(t, linked, "rev-parse", "--path-format=absolute", "--git-path", "index")
	require.Contains(t, index, "worktrees")
}

func TestGuardRenameKeepsBothSidesVisible(t *testing.T) {
	root, base := guardRepository(t)
	git(t, root, "mv", "internal/b/b.go", "internal/b/moved.go")
	candidate := commitAll(t, root, "rename")
	status, stdout, stderr := runGuard(t, root, base, "--candidate", candidate)
	result := requireGuardPass(t, status, stdout, stderr, "implementation")
	require.Contains(t, result.Paths.Paths, "internal/b/b.go")
	require.Contains(t, result.Paths.Paths, "internal/b/moved.go")
}

func TestGuardRequiresCanonicalWorktreeRoot(t *testing.T) {
	root, base := guardRepository(t)
	status, stdout, stderr := runGuard(t, filepath.Join(root, "internal", "a"), "--candidate", base)
	require.Equal(t, 2, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stdout)
	require.Equal(t, "valado: invalid invocation\n", stderr)
}

func TestGuardRejectsCandidateAndStagedTogether(t *testing.T) {
	root, base := guardRepository(t)
	status, stdout, stderr := runGuard(t, root, base, "--candidate", base, "--staged")
	require.Equal(t, 2, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stdout)
	require.Equal(t, "valado: invalid invocation\n", stderr)
}
