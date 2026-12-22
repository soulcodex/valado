package changeguard_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainchangeguard "github.com/soulcodex/valado/internal/domain/changeguard"
)

type evidenceSpec struct {
	baseline         domainanalysis.ResultState
	compiled         bool
	impact           domainanalysis.ResultState
	impactComplete   bool
	contextVerified  bool
	controlsComplete bool
	change           domainchangeguard.Change
}

func evidenceFor(t *testing.T, spec evidenceSpec) domainchangeguard.Evidence {
	t.Helper()
	impact, err := domainchangeguard.NewCandidateImpact(spec.impact, spec.impactComplete)
	require.NoError(t, err)
	return domainchangeguard.NewEvidence(
		domainchangeguard.NewBaseline(spec.baseline),
		domainchangeguard.NewCandidate(spec.compiled, impact),
		domainchangeguard.NewVerification(spec.contextVerified, spec.controlsComplete),
		spec.change,
	)
}

func issueKinds(decision domainchangeguard.Decision) []domainchangeguard.IssueKind {
	issues := decision.Issues()
	if len(issues) == 0 {
		return nil
	}
	kinds := make([]domainchangeguard.IssueKind, 0, len(issues))
	for _, issue := range issues {
		kinds = append(kinds, issue.Kind())
	}
	return kinds
}

func issueStates(decision domainchangeguard.Decision) []domainanalysis.ResultState {
	issues := decision.Issues()
	if len(issues) == 0 {
		return nil
	}
	states := make([]domainanalysis.ResultState, 0, len(issues))
	for _, issue := range issues {
		states = append(states, issue.State())
	}
	return states
}

func mustChange(t *testing.T, semantic bool, other, controls int) domainchangeguard.Change {
	t.Helper()
	return domainchangeguard.NewChange(semantic, other, controls)
}
