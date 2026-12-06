package cli_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const guardFormattedManifest = `# Equivalent policy with a comment and different key order.
limits:
  max_findings: 10
components:
  c:
    paths: ["internal/c/**"]
  b:
    paths: ["internal/b/**"]
  a:
    paths: ["internal/a/**"]
rules:
  - allow:
      kinds: [project]
    from: c
    id: c-leaf
  - allow:
      components: [b]
      kinds: [project]
    from: a
    id: a-deps
  - allow:
      kinds: [project]
    from: b
    id: b-leaf
apiVersion: "valado.soulcodex.link/v1alpha1"
`

func TestGuardAllowedImplementationPasses(t *testing.T) {
	root, base := guardRepository(t)
	writeFile(t, filepath.Join(root, "internal", "a", "a.go"),
		`package a

import "example.com/guard/internal/b"

func A() string { return b.B() + "!" }
`)
	candidate := commitAll(t, root, "allowed code")
	status, stdout, stderr := runGuard(t, root, base, "--candidate", candidate)
	result := requireGuardPass(t, status, stdout, stderr, "implementation")
	require.False(t, result.ReviewRequired)
	require.False(t, result.ProposalReviewable)
	require.Equal(t, 1, result.Paths.Count)
	require.Equal(t, []string{"internal/a/a.go"}, result.Paths.Paths)
	require.True(t, result.Policy.Comparable)
	require.True(t, *result.Policy.Equivalent)
	require.Equal(t, 0, result.Policy.ChangeCount)
}

func TestGuardForbiddenImportFailsAtRealSource(t *testing.T) {
	root, base := guardRepository(t)
	writeFile(t, filepath.Join(root, "internal", "a", "a.go"), guardForbiddenA)
	candidate := commitAll(t, root, "forbidden import")
	status, stdout, stderr := runGuard(t, root, base, "--candidate", candidate)
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	result := decodeGuard(t, stdout)
	require.Equal(t, "violation", result.Result)
	require.Equal(t, "implementation", result.Classification)
	require.False(t, result.TechnicalReady)
	require.NotNil(t, result.CandidateImpact)
	require.NotNil(t, result.CandidateImpact.Check)
	require.Equal(t, "violation", result.CandidateImpact.Check.State)
	require.Equal(t, 1, result.CandidateImpact.Check.Summary.Violations)
	require.Len(t, result.CandidateImpact.Check.Findings, 1)
	finding := result.CandidateImpact.Check.Findings[0]
	require.Equal(t, "dependency-not-allowed", finding.Code)
	require.NotNil(t, finding.Location)
	require.Equal(t, "internal/a/a.go", finding.Location.Path)
}

func TestGuardEquivalentPolicyFormattingStaysImplementation(t *testing.T) {
	root, base := guardRepository(t)
	writeFile(t, filepath.Join(root, "valado.yaml"), guardFormattedManifest)
	writeFile(t, filepath.Join(root, "internal", "a", "a.go"),
		`package a

import "example.com/guard/internal/b"

func A() string { return b.B() + "!!" }
`)
	candidate := commitAll(t, root, "formatting and code")
	status, stdout, stderr := runGuard(t, root, base, "--candidate", candidate)
	result := requireGuardPass(t, status, stdout, stderr, "implementation")
	require.True(t, result.Policy.Comparable)
	require.True(t, *result.Policy.Equivalent)
	require.Equal(t, 0, result.Policy.ChangeCount)
	require.ElementsMatch(t, []string{"internal/a/a.go", "valado.yaml"}, result.Paths.Paths)
}

func TestGuardTextOutputIsHumanReadableAndSafe(t *testing.T) {
	root, base := guardRepository(t)
	status, stdout, stderr := runGuardWithFormat(t, root, base, base, "text")
	require.Equal(t, 0, status, "stderr=%s stdout=%s", stderr, stdout)
	require.True(t, strings.HasPrefix(stdout, "guard: pass\n"), "text output = %s", stdout)
	require.Contains(t, stdout, "classification: implementation\n")
	require.Contains(t, stdout, "technical-ready: true")
	require.NotContains(t, stdout, root)
}

func runGuardWithFormat(t *testing.T, root, base, candidate, format string) (int, string, string) {
	t.Helper()
	version, goos, goarch, cgo := nativeExpectation(t)
	return run(t,
		"guard", root,
		"--base", base,
		"--candidate", candidate,
		"--go-version", version,
		"--goos", goos,
		"--goarch", goarch,
		"--cgo", cgo,
		"--format", format,
	)
}
