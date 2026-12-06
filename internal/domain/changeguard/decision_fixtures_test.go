package changeguard_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domain "github.com/soulcodex/valado/internal/domain/changeguard"
)

type evidenceSpec struct {
	baseline         domainanalysis.ResultState
	compiled         bool
	impact           domainanalysis.ResultState
	impactComplete   bool
	contextVerified  bool
	controlsComplete bool
	change           domain.Change
}

func evidenceFor(t *testing.T, spec evidenceSpec) domain.Evidence {
	t.Helper()
	impact, err := domain.NewCandidateImpact(spec.impact, spec.impactComplete)
	require.NoError(t, err)
	return domain.NewEvidence(
		domain.NewBaseline(spec.baseline),
		domain.NewCandidate(spec.compiled, impact),
		domain.NewVerification(spec.contextVerified, spec.controlsComplete),
		spec.change,
	)
}

func issueKinds(decision domain.Decision) []domain.IssueKind {
	issues := decision.Issues()
	if len(issues) == 0 {
		return nil
	}
	kinds := make([]domain.IssueKind, 0, len(issues))
	for _, issue := range issues {
		kinds = append(kinds, issue.Kind())
	}
	return kinds
}

func issueStates(decision domain.Decision) []domainanalysis.ResultState {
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

func mustChange(t *testing.T, semantic bool, other, controls int) domain.Change {
	t.Helper()
	change, err := domain.NewChange(semantic, other, controls)
	require.NoError(t, err)
	return change
}
