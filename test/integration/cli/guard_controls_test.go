package cli_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGuardReachedResolutionControlIsNotOrdinary(t *testing.T) {
	root, base := guardRepository(t)
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/guard\n\ngo 1.27.4\n\n// resolution comment\n")
	candidate := commitAll(t, root, "control only")
	status, stdout, stderr := runGuard(t, root, base, "--candidate", candidate)
	result := requireGuardPass(t, status, stdout, stderr, "control-change")
	require.True(t, result.ReviewRequired)
	require.False(t, result.ProposalReviewable)
	require.Equal(t, []string{"go.mod"}, result.Controls.Paths)
	require.Equal(t, []string{"go.mod"}, result.Paths.Paths)
}

func TestGuardExplicitTrustedControlChangeRequiresReview(t *testing.T) {
	root, _ := guardRepository(t)
	writeFile(t, filepath.Join(root, "controls", "tool.txt"), "tool-v1\n")
	base := commitAll(t, root, "trusted control")
	writeFile(t, filepath.Join(root, "controls", "tool.txt"), "tool-v2\n")
	candidate := commitAll(t, root, "control edit")
	status, stdout, stderr := runGuard(t, root, base,
		"--candidate", candidate, "--control", "controls/tool.txt")
	result := requireGuardPass(t, status, stdout, stderr, "control-change")
	require.True(t, result.ReviewRequired)
	require.Equal(t, []string{"controls/tool.txt"}, result.Controls.Paths)
}

func TestGuardMissingExplicitControlIsIncomplete(t *testing.T) {
	root, base := guardRepository(t)
	status, stdout, stderr := runGuard(t, root, base,
		"--candidate", base, "--control", "controls/missing.txt")
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	result := decodeGuard(t, stdout)
	require.Equal(t, "incomplete", result.Result)
	require.False(t, result.TechnicalReady)
	require.False(t, result.ProposalReviewable)
	require.Equal(t, "guard-control-incomplete", result.Findings[0].Code)
}

func TestGuardPolicyPlusControlIsMixed(t *testing.T) {
	root, base := guardRepository(t)
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/guard\n\ngo 1.27.4\n\n// comment\n")
	writeFile(t, filepath.Join(root, "valado.yaml"),
		strings.Replace(guardManifest, "max_findings: 10", "max_findings: 12", 1))
	candidate := commitAll(t, root, "policy plus control")
	status, stdout, stderr := runGuard(t, root, base, "--candidate", candidate)
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	result := decodeGuard(t, stdout)
	require.Equal(t, "mixed-change", result.Classification)
	require.False(t, result.ReviewRequired)
}

func TestGuardInactiveFixtureMetadataIsNotAControl(t *testing.T) {
	root, base := guardRepository(t)
	writeFile(t, filepath.Join(root, "testdata", "fixture", "go.mod"), "module example.com/fixture\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "testdata", "fixture", "README.md"), "# Fixture\n")
	candidate := commitAll(t, root, "fixture metadata")
	status, stdout, stderr := runGuard(t, root, base, "--candidate", candidate)
	result := requireGuardPass(t, status, stdout, stderr, "implementation")
	require.Equal(t, 0, result.Controls.Count)
	require.Empty(t, result.Controls.Paths)
}

func TestGuardBridgeMoveTightenSequence(t *testing.T) {
	root, base := guardRepository(t)
	bridgePolicy := strings.Replace(guardManifest,
		"allow: { components: [b], kinds: [project] }",
		"allow: { components: [b, c], kinds: [project] }", 1)
	writeFile(t, filepath.Join(root, "valado.yaml"), bridgePolicy)
	bridge := commitAll(t, root, "policy bridge")
	status, stdout, stderr := runGuard(t, root, base, "--candidate", bridge)
	requireGuardPass(t, status, stdout, stderr, "policy-proposal")

	writeFile(t, filepath.Join(root, "internal", "a", "a.go"),
		`package a

import "example.com/guard/internal/c"

func A() string { return c.C() }
`)
	moved := commitAll(t, root, "code move")
	status, stdout, stderr = runGuard(t, root, bridge, "--candidate", moved)
	requireGuardPass(t, status, stdout, stderr, "implementation")

	tightened := strings.Replace(bridgePolicy,
		"allow: { components: [b, c], kinds: [project] }",
		"allow: { components: [c], kinds: [project] }", 1)
	writeFile(t, filepath.Join(root, "valado.yaml"), tightened)
	final := commitAll(t, root, "policy tighten")
	status, stdout, stderr = runGuard(t, root, moved, "--candidate", final)
	result := requireGuardPass(t, status, stdout, stderr, "policy-proposal")
	require.True(t, result.ReviewRequired)
}
