package changeguard_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	domain "github.com/soulcodex/valado/internal/domain/changeguard"
)

func TestChangeClassification(t *testing.T) {
	tests := []struct {
		name     string
		semantic bool
		other    int
		controls int
		want     domain.Classification
	}{
		{name: "implementation", want: domain.Implementation},
		{name: "control change", controls: 1, want: domain.ControlChange},
		{name: "policy proposal", semantic: true, want: domain.PolicyProposal},
		{name: "mixed policy and path", semantic: true, other: 1, want: domain.MixedChange},
		{name: "mixed policy and control", semantic: true, controls: 1, other: 1, want: domain.MixedChange},
		{name: "policy with equivalent controls", semantic: true, other: 0, controls: 0, want: domain.PolicyProposal},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			change := domain.NewChange(test.semantic, test.other, test.controls)
			require.Equal(t, test.want, change.Classification())
		})
	}
}
