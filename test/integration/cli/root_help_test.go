package cli_test

import (
	"strings"
	"testing"
)

func TestRootHelpStatesSupportedAdapters(t *testing.T) {
	status, stdout, stderr := run(t, "--help")
	if status != 0 {
		t.Fatalf("status = %d, stderr = %q", status, stderr)
	}
	if strings.Contains(stdout, "Advisory Go dependency-boundary CLI") {
		t.Fatalf("root help identifies Valado as Go-only:\n%s", stdout)
	}
	help := strings.ToLower(stdout)
	if strings.Contains(help, "ships one analysis adapter") {
		t.Fatalf("root help still claims a single adapter:\n%s", stdout)
	}
	for _, want := range []string{"go adapter", "typescript adapter"} {
		if !strings.Contains(help, want) {
			t.Errorf("root help does not describe the %q:\n%s", want, stdout)
		}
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
