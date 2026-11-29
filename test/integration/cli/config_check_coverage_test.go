package cli_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const unclassifiedCoverageManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  command:
    paths: ["cmd/**"]
rules:
  - id: command-deps
    from: command
    allow:
      kinds: [standard-library]
limits: {max_findings: 10}
`

func TestConfigCheckCoverageGapExitsOne(t *testing.T) {
	root := containedRepository(t, unclassifiedCoverageManifest)
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	result := decodeResult(t, stdout)
	require.Equal(t, "invalid-policy", result.Result, "result = %+v, want invalid-policy coverage gap", result)
	require.Equal(t, 1, result.Summary.InvalidPolicy, "result = %+v, want invalid-policy coverage gap", result)
	require.Len(t, result.Findings, 1, "findings = %+v", result.Findings)
	require.Equal(t, "unclassified-first-party-unit", result.Findings[0].Code, "findings = %+v", result.Findings)
	report := decodeReport(t, stdout)
	require.Equal(t, 1, report.Coverage.UnclassifiedSourceUnits.Count, "coverage = %+v", report.Coverage.UnclassifiedSourceUnits)
	require.Equal(t, []string{"internal/app"}, report.Coverage.UnclassifiedSourceUnits.Units, "coverage = %+v", report.Coverage.UnclassifiedSourceUnits)
}
