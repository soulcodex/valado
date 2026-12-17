package cli_test

import (
	"strings"
	"testing"
)

func TestRootHelpStatesConcisePurpose(t *testing.T) {
	status, stdout, stderr := run(t, "--help")
	if status != 0 {
		t.Fatalf("status = %d, stderr = %q", status, stderr)
	}
	const expected = "Check Go and TypeScript dependencies against your declared architectural boundaries."
	firstParagraph, _, _ := strings.Cut(stdout, "\n\n")
	if firstParagraph != expected {
		t.Errorf("root help first paragraph = %q, want %q:\n%s", firstParagraph, expected, stdout)
	}
}

func TestSelectionHelpDocumentsAdapterAndProjectFlags(t *testing.T) {
	for _, args := range [][]string{
		{"config", "check", "--help"},
		{"check", "--help"},
		{"explain", "--help"},
		{"policy", "diff", "--help"},
	} {
		status, stdout, stderr := run(t, args...)
		if status != 0 {
			t.Fatalf("%v status = %d, stderr = %q", args, status, stderr)
		}
		if !strings.Contains(stdout, "--adapter") || !strings.Contains(stdout, "--project") {
			t.Errorf("%v help lacks selection flags:\n%s", args, stdout)
		}
	}
}
