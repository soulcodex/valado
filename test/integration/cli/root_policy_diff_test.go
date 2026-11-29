package cli_test

import (
	"strings"
	"testing"
)

func TestPolicyDiffValidatesRootSelector(t *testing.T) {
	base := rootCheckRepository(t, rootCoverageManifest)
	candidate := rootCheckRepository(t, strings.Replace(rootCoverageManifest,
		"max_findings: 10", "max_findings: 11", 1))
	status, stdout, stderr := run(t, "policy", "diff", base, candidate, "--format", "json")
	if status != 0 || stderr != "" {
		t.Fatalf("status = %d, stderr = %q, stdout = %s", status, stderr, stdout)
	}
	result := decodePolicyDiff(t, stdout)
	if result.Result != "pass" || result.Equivalent == nil || *result.Equivalent {
		t.Fatalf("result = %+v, want completed non-equivalence", result)
	}
	if len(result.Changes) != 1 || result.Changes[0].Entity != "limits" {
		t.Fatalf("changes = %+v, want one limits change", result.Changes)
	}

	uncovered := rootCheckRepository(t, rootUncoveredManifest)
	status, stdout, stderr = run(t, "policy", "diff", base, uncovered, "--format", "json")
	if status != 1 || stderr != "" {
		t.Fatalf("uncovered status = %d, stderr = %q, stdout = %s", status, stderr, stdout)
	}
	result = decodePolicyDiff(t, stdout)
	if result.Result != "invalid-policy" || result.Equivalent != nil ||
		len(result.Findings) == 0 || result.Findings[0].Side != "candidate" {
		t.Fatalf("uncovered result = %+v", result)
	}
	if strings.Contains(stdout, base) || strings.Contains(stdout, uncovered) {
		t.Fatalf("JSON exposed an absolute root: %s", stdout)
	}
}
