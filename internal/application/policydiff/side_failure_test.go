package policydiff

import (
	"errors"
	"testing"

	"github.com/soulcodex/valado/internal/application/configcheck"
	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

func TestCompareAggregatesSideFailuresAndNeverCompares(t *testing.T) {
	valid := compilePolicy(t, `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app: {paths: ["internal/app/**"]}
rules:
  - id: app-deps
    from: app
    allow: {kinds: [standard-library]}
limits: {max_findings: 10}
`)
	tests := []struct {
		name         string
		base         sidePolicy
		candidate    sidePolicy
		adapter      port.Adapter
		wantState    domainanalysis.ResultState
		wantFindings int
		wantBaseHash bool
		wantCandHash bool
	}{
		{
			name:         "invalid base and incomplete candidate",
			base:         sidePolicy{failure: failureFor(t, configcheck.FailureInvalidPolicy, "invalid-selector")},
			candidate:    sidePolicy{plan: valid},
			adapter:      &passAdapter{analyzeErr: errors.New("source unavailable")},
			wantState:    domainanalysis.StateInvalidPolicy,
			wantFindings: 2,
			wantCandHash: true,
		},
		{
			name:         "incomplete base and invalid candidate",
			base:         sidePolicy{plan: valid},
			candidate:    sidePolicy{failure: failureFor(t, configcheck.FailureInvalidPolicy, "invalid-selector")},
			adapter:      &passAdapter{analyzeErr: errors.New("source unavailable")},
			wantState:    domainanalysis.StateInvalidPolicy,
			wantFindings: 2,
			wantBaseHash: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			check := configcheckForPlans(t, map[string]sidePolicy{
				"base":      test.base,
				"candidate": test.candidate,
			}, test.adapter)
			diff, err := New(Dependencies{Checks: check})
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			result, err := diff.CompareAt(t.Context(), Request{BaseRoot: "base", CandidateRoot: "candidate"}, testEvaluationTime)
			if err != nil {
				t.Fatalf("CompareAt: %v", err)
			}
			if result.State() != test.wantState {
				t.Fatalf("state = %s, want %s", result.State(), test.wantState)
			}
			if _, ok := result.Equivalent(); ok {
				t.Fatal("non-pass result claimed equivalence")
			}
			if summary := result.Summary(); summary.Changes() != 0 || summary.Truncated() {
				t.Fatalf("summary = %+v, want no comparison", summary)
			}
			if len(result.Changes()) != 0 {
				t.Fatalf("changes = %+v, want none", result.Changes())
			}
			findings := result.Findings()
			if len(findings) != test.wantFindings {
				t.Fatalf("findings = %+v, want %d", findings, test.wantFindings)
			}
			if findings[0].Side != SideBase || findings[len(findings)-1].Side != SideCandidate {
				t.Fatalf("findings lost side identification: %+v", findings)
			}
			if _, ok := result.BasePolicyHash(); ok != test.wantBaseHash {
				t.Fatalf("base hash availability = %t, want %t", ok, test.wantBaseHash)
			}
			if _, ok := result.CandidatePolicyHash(); ok != test.wantCandHash {
				t.Fatalf("candidate hash availability = %t, want %t", ok, test.wantCandHash)
			}
		})
	}
}

func TestCompareInvalidInvocation(t *testing.T) {
	check := configcheckForPlans(t, nil, &passAdapter{})
	diff, err := New(Dependencies{Checks: check})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	_, err = diff.CompareAt(t.Context(), Request{BaseRoot: "", CandidateRoot: "candidate"}, testEvaluationTime)
	if !errors.Is(err, port.ErrInvalidInvocation) {
		t.Fatalf("error = %v, want invalid invocation", err)
	}
}
