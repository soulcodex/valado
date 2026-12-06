package changeguard_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domain "github.com/soulcodex/valado/internal/domain/changeguard"
)

func TestCandidateOutcomePrecedence(t *testing.T) {
	tests := []struct {
		config domainanalysis.ResultState
		check  domainanalysis.ResultState
		want   domainanalysis.ResultState
	}{
		{config: domainanalysis.StatePass, check: domainanalysis.StatePass, want: domainanalysis.StatePass},
		{config: domainanalysis.StatePass, check: domainanalysis.StateViolation, want: domainanalysis.StateViolation},
		{config: domainanalysis.StateViolation, check: domainanalysis.StatePass, want: domainanalysis.StateViolation},
		{config: domainanalysis.StateIncomplete, check: domainanalysis.StateViolation, want: domainanalysis.StateIncomplete},
		{config: domainanalysis.StateInvalidPolicy, check: domainanalysis.StateIncomplete, want: domainanalysis.StateInvalidPolicy},
		{config: domainanalysis.StateIncomplete, check: domainanalysis.StatePass, want: domainanalysis.StateIncomplete},
	}
	for _, test := range tests {
		require.Equal(t, test.want, domain.CandidateOutcome(test.config, test.check))
	}
}

func TestCandidateImpactRejectsIncompleteCompleteFact(t *testing.T) {
	_, err := domain.NewCandidateImpact(domainanalysis.StateIncomplete, true)
	require.ErrorIs(t, err, domain.ErrInvalidEvidence)

	incomplete, err := domain.NewCandidateImpact(domainanalysis.StateIncomplete, false)
	require.NoError(t, err)
	require.False(t, incomplete.Complete())
}
