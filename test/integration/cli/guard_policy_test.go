package cli_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGuardPolicyOnlyReadyProposalExitsZero(t *testing.T) {
	root, base := guardRepository(t)
	writeFile(t, filepath.Join(root, "valado.yaml"),
		strings.Replace(guardManifest, "max_findings: 10", "max_findings: 12", 1))
	candidate := commitAll(t, root, "policy only")
	status, stdout, stderr := runGuard(t, root, base, "--candidate", candidate)
	result := requireGuardPass(t, status, stdout, stderr, "policy-proposal")
	require.True(t, result.ProposalReviewable)
	require.True(t, result.ReviewRequired)
	require.Equal(t, []string{"valado.yaml"}, result.Paths.Paths)
	require.True(t, result.Policy.Comparable)
	require.False(t, *result.Policy.Equivalent)
	require.Equal(t, 1, result.Policy.ChangeCount)
	require.Len(t, result.Policy.Changes, 1)
	require.Equal(t, "limits", result.Policy.Changes[0].Entity)
}

func TestGuardPolicyOnlyFutureRuleIsReviewableButNotReady(t *testing.T) {
	root, base := guardRepository(t)
	writeFile(t, filepath.Join(root, "valado.yaml"),
		strings.Replace(guardManifest,
			"allow: { components: [b], kinds: [project] }",
			"allow: { kinds: [standard-library] }", 1))
	candidate := commitAll(t, root, "future policy")
	status, stdout, stderr := runGuard(t, root, base, "--candidate", candidate)
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	result := decodeGuard(t, stdout)
	require.Equal(t, "policy-proposal", result.Classification)
	require.Equal(t, "violation", result.Result)
	require.False(t, result.TechnicalReady)
	require.True(t, result.ProposalReviewable)
	require.True(t, result.ReviewRequired)
	require.NotNil(t, result.CandidateImpact)
	require.NotNil(t, result.CandidateImpact.Check)
	require.Equal(t, "violation", result.CandidateImpact.Check.State)
	require.Equal(t, "guard-proposal-impact", result.Findings[0].Code)
}

func TestGuardMixedWeakeningCannotRescueForbiddenImport(t *testing.T) {
	root, base := guardRepository(t)
	writeFile(t, filepath.Join(root, "internal", "a", "a.go"), guardForbiddenA)
	writeFile(t, filepath.Join(root, "valado.yaml"),
		strings.Replace(guardManifest,
			"allow: { components: [b], kinds: [project] }",
			"allow: { components: [b, c], kinds: [project] }", 1))
	candidate := commitAll(t, root, "weakening plus forbidden import")
	status, stdout, stderr := runGuard(t, root, base, "--candidate", candidate)
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	result := decodeGuard(t, stdout)
	require.Equal(t, "mixed-change", result.Classification)
	require.Equal(t, "violation", result.Result)
	require.False(t, result.TechnicalReady)
	require.False(t, result.ProposalReviewable)
	require.False(t, result.ReviewRequired)
	require.NotNil(t, result.CandidateImpact)
	require.Equal(t, "pass", result.CandidateImpact.Check.State,
		"the weakened final pair must still pass to prove the evasion")
	require.Contains(t, result.Paths.Paths, "valado.yaml")
	require.Contains(t, result.Paths.Paths, "internal/a/a.go")
}

func TestGuardCumulativeSplitCommitsStayMixed(t *testing.T) {
	root, base := guardRepository(t)
	writeFile(t, filepath.Join(root, "internal", "a", "a.go"),
		`package a

import "example.com/guard/internal/b"

func A() string { return b.B() + "!" }
`)
	commitAll(t, root, "code first")
	writeFile(t, filepath.Join(root, "valado.yaml"),
		strings.Replace(guardManifest, "max_findings: 10", "max_findings: 12", 1))
	candidate := commitAll(t, root, "policy second")
	status, stdout, stderr := runGuard(t, root, base, "--candidate", candidate)
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	result := decodeGuard(t, stdout)
	require.Equal(t, "mixed-change", result.Classification)
	require.Equal(t, "violation", result.Result)
	require.Contains(t, result.Paths.Paths, "internal/a/a.go")
	require.Contains(t, result.Paths.Paths, "valado.yaml")
}

func TestGuardRationaleFileIsStillMixed(t *testing.T) {
	root, base := guardRepository(t)
	writeFile(t, filepath.Join(root, "valado.yaml"),
		strings.Replace(guardManifest, "max_findings: 10", "max_findings: 12", 1))
	writeFile(t, filepath.Join(root, "docs", "proposal.md"), "# Proposal\n\nRationale belongs in the PR body.\n")
	candidate := commitAll(t, root, "policy plus rationale")
	status, stdout, stderr := runGuard(t, root, base, "--candidate", candidate)
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	result := decodeGuard(t, stdout)
	require.Equal(t, "mixed-change", result.Classification)
	require.False(t, result.ProposalReviewable)
	require.Contains(t, result.Paths.Paths, "docs/proposal.md")
}

func TestGuardKitchenSinkFlagsAreRejected(t *testing.T) {
	root, base := guardRepository(t)
	version, goos, goarch, cgo := nativeExpectation(t)
	for _, extra := range [][]string{
		{"--intent", "approve"},
		{"--approved"},
		{"--force"},
		{"--baseline-update"},
	} {
		args := append([]string{
			"guard", root, "--base", base, "--candidate", base,
			"--go-version", version, "--goos", goos, "--goarch", goarch, "--cgo", cgo,
		}, extra...)
		status, stdout, stderr := run(t, args...)
		require.Equal(t, 2, status, "%v status; stdout=%s stderr=%s", extra, stdout, stderr)
		require.Empty(t, stdout)
		require.Equal(t, "valado: invalid invocation\n", stderr)
	}
}
