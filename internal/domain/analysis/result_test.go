package analysis_test

import (
	"testing"

	"github.com/soulcodex/valado/internal/domain/analysis"
)

func TestResultSortsAndCopiesFindings(t *testing.T) {
	firstInput := baseFindingInput(t)
	first := mustFinding(t, firstInput)

	secondInput := baseFindingInput(t)
	secondInput.Code = mustCode(t, "dependency-unresolved")
	second := mustFinding(t, secondInput)

	hash := mustPolicyHash(t, 100)
	summary, err := analysis.NewResultSummary(analysis.ResultCounts{
		Units:      1,
		Edges:      2,
		Violations: 2,
	}, false)
	if err != nil {
		t.Fatalf("NewResultSummary: %v", err)
	}
	provenance, err := analysis.NewProvenance(mustLogicalPath(t, "policies/valado.yaml"))
	if err != nil {
		t.Fatalf("NewProvenance: %v", err)
	}
	result, err := analysis.NewResult(analysis.ResultInput{
		State:      analysis.StateViolation,
		PolicyHash: hash,
		Summary:    summary,
		Findings:   []analysis.Finding{second, first},
		Provenance: provenance,
	})
	if err != nil {
		t.Fatalf("NewResult: %v", err)
	}

	findings := result.Findings()
	if len(findings) != 2 {
		t.Fatalf("len(Findings()) = %d", len(findings))
	}
	if findings[0].ID().String() >= findings[1].ID().String() {
		t.Fatalf("findings are not sorted by ID: %s, %s", findings[0].ID(), findings[1].ID())
	}
	findings[0] = second
	if result.Findings()[0].ID() == second.ID() && result.Findings()[1].ID() == second.ID() {
		t.Fatal("mutating returned findings changed the result")
	}
}

func TestResultRejectsPassWithFindings(t *testing.T) {
	finding := mustFinding(t, baseFindingInput(t))
	summary, err := analysis.NewResultSummary(analysis.ResultCounts{Units: 1, Edges: 1, Violations: 1}, false)
	if err != nil {
		t.Fatalf("NewResultSummary: %v", err)
	}
	provenance, err := analysis.NewProvenance(mustLogicalPath(t, "valado.yaml"))
	if err != nil {
		t.Fatalf("NewProvenance: %v", err)
	}
	if _, err := analysis.NewResult(analysis.ResultInput{
		State:      analysis.StatePass,
		PolicyHash: mustPolicyHash(t, 100),
		Summary:    summary,
		Findings:   []analysis.Finding{finding},
		Provenance: provenance,
	}); err == nil {
		t.Fatal("pass result with findings succeeded")
	}
}
