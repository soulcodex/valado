package cli_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGuardStagedUsesIndexTruthNotWorktree(t *testing.T) {
	root, base := guardRepository(t)
	writeFile(t, filepath.Join(root, "internal", "a", "a.go"), guardForbiddenA)
	git(t, root, "add", "internal/a/a.go")
	writeFile(t, filepath.Join(root, "internal", "a", "a.go"), guardAllowedA)

	status, stdout, stderr := runGuard(t, root, base, "--staged")
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	result := decodeGuard(t, stdout)
	require.Equal(t, "implementation", result.Classification)
	require.Equal(t, "violation", result.Result)
	require.Equal(t, "staged", result.Candidate.Kind)
	require.Equal(t, base, result.Candidate.OID)
	require.NotEmpty(t, result.Candidate.IndexDigest)
	require.NotNil(t, result.CandidateImpact)
	require.Equal(t, "violation", result.CandidateImpact.Check.State)
	stagedDigest := result.Candidate.IndexDigest

	git(t, root, "add", "internal/a/a.go")
	status, stdout, stderr = runGuard(t, root, base, "--staged")
	result = requireGuardPass(t, status, stdout, stderr, "implementation")
	require.NotEqual(t, stagedDigest, result.Candidate.IndexDigest)
}

func TestGuardCapturesOnlyCallerIndexSelection(t *testing.T) {
	root, base := guardRepository(t)
	writeFile(t, filepath.Join(root, "internal", "a", "a.go"), guardForbiddenA)
	git(t, root, "add", "internal/a/a.go")
	alternate := filepath.Join(root, ".git", "guard-alternate-index")
	data, err := os.ReadFile(filepath.Join(root, ".git", "index"))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(alternate, data, 0o600))

	writeFile(t, filepath.Join(root, "internal", "a", "a.go"), guardAllowedA)
	git(t, root, "add", "internal/a/a.go")

	t.Setenv("GIT_INDEX_FILE", alternate)
	status, stdout, stderr := runGuard(t, root, base, "--staged")
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	result := decodeGuard(t, stdout)
	require.Equal(t, "violation", result.Result)
	require.NotNil(t, result.CandidateImpact)
	require.Equal(t, 1, result.CandidateImpact.Check.Summary.Violations)
}

func TestGuardRejectsEmptyOrEscapingIndexSelection(t *testing.T) {
	root, base := guardRepository(t)
	outside := t.TempDir() + "/outside-index"
	require.NoError(t, os.WriteFile(outside, []byte("not an index"), 0o600))
	for _, selection := range []string{"", outside} {
		t.Setenv("GIT_INDEX_FILE", selection)
		status, stdout, stderr := runGuard(t, root, base, "--staged")
		require.Equal(t, 1, status, "selection=%q stderr=%s stdout=%s", selection, stderr, stdout)
		result := decodeGuard(t, stdout)
		require.Equal(t, "incomplete", result.Result)
		require.Equal(t, "guard-snapshot-rejected", result.Findings[0].Code)
	}
}

func TestGuardUnmergedIndexIsRejected(t *testing.T) {
	root, _ := guardRepository(t)
	git(t, root, "checkout", "-q", "-b", "side")
	writeFile(t, filepath.Join(root, "internal", "a", "a.go"),
		`package a

import "example.com/guard/internal/b"

func A() string { return b.B() + " side" }
`)
	git(t, root, "commit", "-qam", "side")
	git(t, root, "checkout", "-q", "main")
	writeFile(t, filepath.Join(root, "internal", "a", "a.go"),
		`package a

import "example.com/guard/internal/b"

func A() string { return b.B() + " main" }
`)
	main := commitAll(t, root, "main")
	runGitAllowFailure(t, root, "merge", "side")

	status, stdout, stderr := runGuard(t, root, main, "--staged")
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	result := decodeGuard(t, stdout)
	require.Equal(t, "incomplete", result.Result)
	require.Equal(t, "guard-snapshot-rejected", result.Findings[0].Code)
	require.False(t, result.TechnicalReady)
}

func TestGuardIntentToAddIsRejected(t *testing.T) {
	root, base := guardRepository(t)
	writeFile(t, filepath.Join(root, "internal", "b", "new.go"), "package b\n\nfunc New() string { return \"new\" }\n")
	git(t, root, "add", "-N", "internal/b/new.go")
	status, stdout, stderr := runGuard(t, root, base, "--staged")
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	result := decodeGuard(t, stdout)
	require.Equal(t, "incomplete", result.Result)
	require.Equal(t, "guard-snapshot-rejected", result.Findings[0].Code)
}

func TestGuardPrivateSparseEntryRejectedIndependentOfSourceFlags(t *testing.T) {
	for _, sourceFlags := range []string{"false", "unset"} {
		t.Run(sourceFlags, func(t *testing.T) {
			root, base := sparseRepository(t)
			if sourceFlags == "false" {
				git(t, root, "config", "core.sparseCheckout", "false")
				git(t, root, "config", "core.sparseCheckoutCone", "false")
				git(t, root, "config", "index.sparse", "false")
			} else {
				removeGitConfig(t, root, "core.sparseCheckout")
				removeGitConfig(t, root, "core.sparseCheckoutCone")
				removeGitConfig(t, root, "index.sparse")
			}
			before := snapshotTree(t, filepath.Join(root, ".git"))
			status, stdout, stderr := runGuard(t, root, base, "--staged")
			require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
			result := decodeGuard(t, stdout)
			require.Equal(t, "incomplete", result.Result)
			require.Equal(t, "guard-snapshot-rejected", result.Findings[0].Code)
			after := snapshotTree(t, filepath.Join(root, ".git"))
			require.Equal(t, before, after)
		})
	}
}

func sparseRepository(t *testing.T) (string, string) {
	t.Helper()
	root, _ := guardRepository(t)
	writeFile(t, filepath.Join(root, "other", "data.txt"), "other\n")
	base := commitAll(t, root, "other directory")
	git(t, root, "sparse-checkout", "init", "--cone")
	git(t, root, "sparse-checkout", "set", "--sparse-index", "internal")
	return root, base
}

func removeGitConfig(t *testing.T, root, key string) {
	t.Helper()
	command := exec.CommandContext(t.Context(), "git", "config", "--unset-all", key)
	command.Dir = root
	if err := command.Run(); err != nil {
		var exitError *exec.ExitError
		if !errors.As(err, &exitError) || exitError.ExitCode() != 5 {
			t.Fatalf("git config --unset-all %s: %v", key, err)
		}
	}
}

func runGitAllowFailure(t *testing.T, root string, args ...string) {
	t.Helper()
	command := exec.CommandContext(t.Context(), "git", args...)
	command.Dir = root
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	require.Error(t, command.Run(), "git %v should fail, stdout=%s stderr=%s", args, stdout.String(), stderr.String())
}
