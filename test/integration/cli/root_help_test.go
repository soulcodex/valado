package cli_test

import (
	"strings"
	"testing"
)

func TestRootHelpStatesArchitecturalFitnessAndShippedGoAdapter(t *testing.T) {
	status, stdout, stderr := run(t, "--help")
	if status != 0 {
		t.Fatalf("status = %d, stderr = %q", status, stderr)
	}
	if strings.Contains(stdout, "Advisory Go dependency-boundary CLI") {
		t.Fatalf("root help identifies Valado as Go-only:\n%s", stdout)
	}
	help := strings.ToLower(stdout)
	for _, want := range []string{
		"developer-declared architectural boundaries",
		"declarative fitness functions",
		"go-owned, language-independent policy core",
		"native in-process analysis of direct imports",
		"ships one analysis adapter",
		"the go adapter",
	} {
		if !strings.Contains(help, want) {
			t.Errorf("root help does not mention %q:\n%s", want, stdout)
		}
	}
}
