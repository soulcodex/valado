package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const runtimeForbiddenA = `package a

import "example.com/runtime/internal/c"

func A() string { return c.C() + "!" }
`

const runtimeAllowedA = `package a

import "example.com/runtime/internal/b"

func A() string { return b.B() }
`

const runtimeRepairedA = `package a

import "example.com/runtime/internal/b"

func A() string { return b.B() } // repaired
`

func TestBuiltHooksEnforceExactStagedAndCumulativeChanges(t *testing.T) {
	binary := buildBinary(t, repositoryRoot(t), "")
	root, base := runtimeRepository(t)
	requireSetup(t, binary, root, base)

	writeFile(t, filepath.Join(root, "internal", "a", "a.go"), runtimeForbiddenA)
	git(t, root, "add", "internal/a/a.go")
	writeFile(t, filepath.Join(root, "internal", "a", "a.go"), runtimeRepairedA)
	status, _, stderr := tryCommit(t, root, "staged bad with unstaged repair")
	require.NotEqual(t, 0, status)
	require.Contains(t, stderr, "guard-candidate-not-ready")
	require.Equal(t, base, git(t, root, "rev-parse", "HEAD"))

	git(t, root, "add", "internal/a/a.go")
	status, _, stderr = tryCommit(t, root, "ordinary repair")
	require.Equal(t, 0, status, "stderr=%s", stderr)
	repaired := git(t, root, "rev-parse", "HEAD")

	writeFile(t, filepath.Join(root, "internal", "b", "b.go"),
		"package b\n\nfunc B() string { return \"b!\" }\n")
	writeFile(t, filepath.Join(root, "internal", "a", "a.go"), runtimeForbiddenA)
	git(t, root, "add", "internal/a/a.go", "internal/b/b.go")
	status, _, stderr = runGitCommand(t, root, "commit", "-m", "partial", "--", "internal/b/b.go")
	require.Equal(t, 0, status, "partial commit must check only its selected index: %s", stderr)
	status, _, stderr = tryCommit(t, root, "remaining bad change")
	require.NotEqual(t, 0, status)
	require.Contains(t, stderr, "guard-candidate-not-ready")

	writeFile(t, filepath.Join(root, "internal", "a", "a.go"), runtimeAllowedA)
	writeFile(t, filepath.Join(root, "valado.yaml"),
		strings.Replace(guardManifest, "max_findings: 10", "max_findings: 12", 1))
	git(t, root, "add", "internal/a/a.go", "valado.yaml")
	status, _, stderr = tryCommit(t, root, "cumulative mixed")
	require.NotEqual(t, 0, status)
	require.Contains(t, stderr, "guard-mixed-change")
	require.Equal(t, repaired, git(t, root, "rev-parse", "HEAD~1"))
}

func TestBuiltHooksPolicyProposalSubmitsButGuardStillExitsOne(t *testing.T) {
	binary := buildBinary(t, repositoryRoot(t), "")
	root, base := runtimeRepository(t)
	requireSetup(t, binary, root, base)

	writeFile(t, filepath.Join(root, "valado.yaml"), strings.Replace(
		guardManifest,
		"allow: { components: [b], kinds: [project] }",
		"allow: { kinds: [standard-library] }",
		1,
	))
	git(t, root, "add", "valado.yaml")
	status, _, stderr := tryCommit(t, root, "future policy proposal")
	require.Equal(t, 0, status, "complete reviewable proposal may be submitted: %s", stderr)
	candidate := git(t, root, "rev-parse", "HEAD")

	version, goos, goarch, cgo := nativeExpectation(t)
	status, stdout, stderr := runHookBinary(t, binary, root,
		"guard", "--base", base, "--candidate", candidate, "--format", "json",
		"--go-version", version, "--goos", goos, "--goarch", goarch, "--cgo", cgo,
	)
	require.Equal(t, 1, status, "stderr=%s", stderr)
	require.Contains(t, stdout, `"classification":"policy-proposal"`)
	require.Contains(t, stdout, `"technicalReady":false`)
	require.Contains(t, stdout, `"proposalReviewable":true`)
}

func TestBuiltHooksFailClosedOnTamperAndMissingBinary(t *testing.T) {
	binary := buildBinary(t, repositoryRoot(t), "")
	root, base := runtimeRepository(t)
	requireSetup(t, binary, root, base)
	receiptPath := filepath.Join(root, ".git", "hooks", "valado-pre-commit.json")
	launcherPath := filepath.Join(root, ".git", "hooks", "pre-commit")
	receipt, err := os.ReadFile(receiptPath)
	require.NoError(t, err)

	writeFile(t, filepath.Join(root, "internal", "b", "b.go"),
		"package b\n\nfunc B() string { return \"b!\" }\n")
	git(t, root, "add", "internal/b/b.go")
	require.NoError(t, os.WriteFile(receiptPath, append(receipt, '\n'), 0o600))
	status, _, stderr := tryCommit(t, root, "tampered receipt")
	require.NotEqual(t, 0, status)
	require.Contains(t, stderr, "managed hook installation is invalid")
	require.Equal(t, base, git(t, root, "rev-parse", "HEAD"))

	require.NoError(t, os.WriteFile(receiptPath, receipt, 0o600))
	status, _, stderr = tryCommit(t, root, "restored receipt")
	require.Equal(t, 0, status, "stderr=%s", stderr)

	writeFile(t, filepath.Join(root, "internal", "b", "b.go"),
		"package b\n\nfunc B() string { return \"b!!\" }\n")
	git(t, root, "add", "internal/b/b.go")
	moved := binary + ".moved"
	require.NoError(t, os.Rename(binary, moved))
	defer func() { require.NoError(t, os.Rename(moved, binary)) }()
	status, _, _ = tryCommit(t, root, "missing executable")
	require.NotEqual(t, 0, status)
	_, err = os.Stat(launcherPath)
	require.NoError(t, err, "failed exec must not delete the launcher")
}

func TestBuiltHooksApplyToLinkedWorktrees(t *testing.T) {
	binary := buildBinary(t, repositoryRoot(t), "")
	root, base := runtimeRepository(t)
	requireSetup(t, binary, root, base)
	linked := filepath.Join(t.TempDir(), "linked")
	git(t, root, "worktree", "add", "-q", "-b", "feature", linked)

	writeFile(t, filepath.Join(linked, "internal", "a", "a.go"), runtimeForbiddenA)
	git(t, linked, "add", "internal/a/a.go")
	status, _, stderr := tryCommit(t, linked, "linked worktree violation")
	require.NotEqual(t, 0, status)
	require.Contains(t, stderr, "guard-candidate-not-ready")
	require.Equal(t, base, git(t, linked, "rev-parse", "HEAD"))
}
