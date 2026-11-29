package cli_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const equivalentManifest = `# Comments and map order do not change semantics.
limits:
  max_findings: 10
components:
  application:
    paths: ["internal/**"]
rules:
  - allow:
      kinds: [standard-library, project, external]
    from: application
    id: application-deps
    kind: standard
apiVersion: "valado.soulcodex.link/v1alpha1"
`

func TestPolicyDiffEquivalentJSONIsACompletedPass(t *testing.T) {
	base := containedRepository(t, validManifest)
	candidate := containedRepository(t, equivalentManifest)
	status, stdout, stderr := run(t, "policy", "diff", base, candidate, "--format", "json")
	require.Equal(t, 0, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	result := decodePolicyDiff(t, stdout)
	require.Equal(t, "valado.soulcodex.link/v1alpha1", result.APIVersion, "result envelope = %+v", result)
	require.Equal(t, "PolicyDiffResult", result.Kind, "result envelope = %+v", result)
	require.Equal(t, "pass", result.Result, "result envelope = %+v", result)
	require.NotNil(t, result.Equivalent, "equivalent = %v, want true", result.Equivalent)
	require.True(t, *result.Equivalent, "equivalent = %v, want true", result.Equivalent)
	require.NotNil(t, result.Base, "policy hashes = %+v / %+v", result.Base, result.Candidate)
	require.NotNil(t, result.Candidate, "policy hashes = %+v / %+v", result.Base, result.Candidate)
	require.Len(t, result.Base.PolicyHash, 64, "policy hashes = %+v / %+v", result.Base, result.Candidate)
	require.Len(t, result.Candidate.PolicyHash, 64, "policy hashes = %+v / %+v", result.Base, result.Candidate)
	require.Equal(t, result.Base.PolicyHash, result.Candidate.PolicyHash,
		"equivalent policies have different hashes")
	require.Equal(t, 0, result.Summary.Changes, "summary = %+v, want no changes", result.Summary)
	require.False(t, result.Summary.Truncated, "summary = %+v, want no changes", result.Summary)
	require.NotNil(t, result.Changes, "changes = %+v, want an empty array", result.Changes)
	require.Len(t, result.Changes, 0, "changes = %+v, want an empty array", result.Changes)
	require.NotNil(t, result.Findings, "findings = %+v, want an empty array", result.Findings)
	require.Len(t, result.Findings, 0, "findings = %+v, want an empty array", result.Findings)
	require.Contains(t, stdout, `"changes":[]`, "JSON lacks empty arrays: %s", stdout)
	require.Contains(t, stdout, `"findings":[]`, "JSON lacks empty arrays: %s", stdout)
	require.NotContains(t, stdout, base, "JSON exposed an absolute repository root")
	require.NotContains(t, stdout, candidate, "JSON exposed an absolute repository root")
}

func TestPolicyDiffNonEquivalentExitsZeroAndReportsChanges(t *testing.T) {
	base := containedRepository(t, validManifest)
	candidate := containedRepository(t, strings.Replace(validManifest, "max_findings: 10", "max_findings: 11", 1))
	status, stdout, stderr := run(t, "policy", "diff", base, candidate, "--format", "json")
	require.Equal(t, 0, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	result := decodePolicyDiff(t, stdout)
	require.Equal(t, "pass", result.Result, "result = %+v, want completed non-equivalence", result)
	require.NotNil(t, result.Equivalent, "result = %+v, want completed non-equivalence", result)
	require.False(t, *result.Equivalent, "result = %+v, want completed non-equivalence", result)
	require.NotEqual(t, result.Candidate.PolicyHash, result.Base.PolicyHash,
		"different policies produced the same hash")
	require.Equal(t, 1, result.Summary.Changes, "summary = %+v, want one exact change", result.Summary)
	require.False(t, result.Summary.Truncated, "summary = %+v, want one exact change", result.Summary)
	require.Len(t, result.Changes, 1, "changes = %+v, want one changed limits entity", result.Changes)
	require.Equal(t, "changed", result.Changes[0].Action, "changes = %+v", result.Changes)
	require.Equal(t, "limits", result.Changes[0].Entity, "changes = %+v", result.Changes)
	require.Equal(t, "limits", result.Changes[0].Identity, "changes = %+v", result.Changes)
	for _, forbidden := range []string{"sourceUnit", "targetUnit", "accepted", "tightening", "broadening"} {
		require.NotContains(t, stdout, forbidden, "JSON contains forbidden field %q", forbidden)
	}
	require.NotContains(t, stdout, base, "JSON exposed an absolute repository root")
	require.NotContains(t, stdout, candidate, "JSON exposed an absolute repository root")
}

func TestPolicyDiffInvalidAndIncompleteSidesExitOne(t *testing.T) {
	valid := containedRepository(t, validManifest)
	invalid := containedRepository(t, absoluteSelectorManifest)
	incomplete := t.TempDir()
	writeFile(t, filepath.Join(incomplete, "README.md"), "# Service\n")
	writeFile(t, filepath.Join(incomplete, "valado.yaml"), validManifest)

	tests := []struct {
		name      string
		base      string
		candidate string
		result    string
		side      string
	}{
		{name: "invalid candidate", base: valid, candidate: invalid, result: "invalid-policy", side: "candidate"},
		{name: "incomplete candidate", base: valid, candidate: incomplete, result: "incomplete", side: "candidate"},
		{name: "invalid precedence", base: invalid, candidate: incomplete, result: "invalid-policy", side: "base"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			status, stdout, stderr := run(t, "policy", "diff", test.base, test.candidate, "--format", "json")
			require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
			require.Empty(t, stderr)
			result := decodePolicyDiff(t, stdout)
			require.Equal(t, test.result, result.Result, "result = %+v, want %s", result, test.result)
			require.Equal(t, "PolicyDiffResult", result.Kind, "result = %+v, want %s", result, test.result)
			require.Nil(t, result.Equivalent, "non-pass result claimed equivalence: %v", result.Equivalent)
			require.Equal(t, 0, result.Summary.Changes, "non-pass result fabricated comparison data: %+v", result.Summary)
			require.False(t, result.Summary.Truncated, "non-pass result fabricated comparison data: %+v", result.Summary)
			require.Len(t, result.Changes, 0, "non-pass result fabricated comparison data: %+v", result.Changes)
			require.NotEmpty(t, result.Findings, "findings = %+v, want side %s", result.Findings, test.side)
			require.Equal(t, test.side, result.Findings[0].Side, "findings = %+v, want side %s", result.Findings, test.side)
			require.NotContains(t, stdout, test.base, "JSON exposed an absolute repository root")
			require.NotContains(t, stdout, test.candidate, "JSON exposed an absolute repository root")
			require.NotContains(t, stdout, "/absolute/private/root", "JSON echoed raw policy text")
		})
	}
}

func TestPolicyDiffUsesDistinctContainedConfigOverrides(t *testing.T) {
	base := containedRepository(t, absoluteSelectorManifest)
	candidate := containedRepository(t, absoluteSelectorManifest)
	writeFile(t, filepath.Join(base, "policies", "base.yaml"), validManifest)
	writeFile(t, filepath.Join(candidate, "policies", "candidate.yaml"),
		strings.Replace(validManifest, "max_findings: 10", "max_findings: 11", 1))
	status, stdout, stderr := run(
		t,
		"policy", "diff", base, candidate,
		"--base-config", "policies/base.yaml",
		"--candidate-config", "policies/candidate.yaml",
		"--format", "json",
	)
	require.Equal(t, 0, status, "stderr=%s stdout=%s", stderr, stdout)
	result := decodePolicyDiff(t, stdout)
	require.Equal(t, "pass", result.Result, "result = %+v, want completed non-equivalence", result)
	require.NotNil(t, result.Equivalent, "result = %+v, want completed non-equivalence", result)
	require.False(t, *result.Equivalent, "result = %+v, want completed non-equivalence", result)
	require.Len(t, result.Changes, 1, "changes = %+v, want the override-derived limits change", result.Changes)
	require.Equal(t, "limits", result.Changes[0].Entity, "changes = %+v, want the override-derived limits change", result.Changes)
}

func TestPolicyDiffTextRendersTypedSemantics(t *testing.T) {
	base := containedRepository(t, validManifest)
	candidate := containedRepository(t, strings.Replace(validManifest, "max_findings: 10", "max_findings: 11", 1))
	status, stdout, stderr := run(t, "policy", "diff", base, candidate)
	require.Equal(t, 0, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	require.True(t, strings.HasPrefix(stdout, "policy diff: pass\n"), "text output = %s", stdout)
	require.Contains(t, stdout, "equivalent: false\n", "text output = %s", stdout)
	require.Contains(t, stdout, "summary: changes=1 truncated=false\n", "text output = %s", stdout)
	require.Contains(t, stdout, "- changed limits limits\n", "text output = %s", stdout)
	require.Contains(t, stdout, "findings: none\n", "text output = %s", stdout)
	require.NotContains(t, stdout, base, "text exposed an absolute repository root")
	require.NotContains(t, stdout, candidate, "text exposed an absolute repository root")
}
