package changeguard_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

func TestLocalSubmissionPermittedOnlyForReadyOrReviewableProposal(t *testing.T) {
	tests := []struct {
		name string
		spec evidenceSpec
		want bool
	}{
		{
			name: "ready implementation",
			spec: evidenceSpec{
				baseline: domainanalysis.StatePass, compiled: true,
				impact: domainanalysis.StatePass, impactComplete: true,
				contextVerified: true, controlsComplete: true,
				change: mustChange(t, false, 0, 0),
			},
			want: true,
		},
		{
			name: "ready policy proposal",
			spec: evidenceSpec{
				baseline: domainanalysis.StatePass, compiled: true,
				impact: domainanalysis.StatePass, impactComplete: true,
				contextVerified: true, controlsComplete: true,
				change: mustChange(t, true, 0, 0),
			},
			want: true,
		},
		{
			name: "non-ready complete policy proposal",
			spec: evidenceSpec{
				baseline: domainanalysis.StatePass, compiled: true,
				impact: domainanalysis.StateViolation, impactComplete: true,
				contextVerified: true, controlsComplete: true,
				change: mustChange(t, true, 0, 0),
			},
			want: true,
		},
		{
			name: "incomplete policy proposal",
			spec: evidenceSpec{
				baseline: domainanalysis.StatePass, compiled: true,
				impact: domainanalysis.StateViolation, impactComplete: false,
				contextVerified: true, controlsComplete: true,
				change: mustChange(t, true, 0, 0),
			},
			want: false,
		},
		{
			name: "mixed change",
			spec: evidenceSpec{
				baseline: domainanalysis.StatePass, compiled: true,
				impact: domainanalysis.StatePass, impactComplete: true,
				contextVerified: true, controlsComplete: true,
				change: mustChange(t, true, 1, 0),
			},
			want: false,
		},
		{
			name: "failing implementation",
			spec: evidenceSpec{
				baseline: domainanalysis.StatePass, compiled: true,
				impact: domainanalysis.StateViolation, impactComplete: true,
				contextVerified: true, controlsComplete: true,
				change: mustChange(t, false, 0, 0),
			},
			want: false,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			decision := evidenceFor(t, test.spec).Decision()
			require.Equal(t, test.want, decision.LocalSubmissionPermitted())
		})
	}
}
