package changeguard_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	domainchangeguard "github.com/soulcodex/valado/internal/domain/changeguard"
)

func TestChangeClassification(t *testing.T) {
	tests := []struct {
		name     string
		semantic bool
		other    int
		controls int
		want     domainchangeguard.Classification
	}{
		{name: "implementation", want: domainchangeguard.Implementation},
		{name: "control change", controls: 1, want: domainchangeguard.ControlChange},
		{name: "policy proposal", semantic: true, want: domainchangeguard.PolicyProposal},
		{name: "mixed policy and path", semantic: true, other: 1, want: domainchangeguard.MixedChange},
		{name: "mixed policy and control", semantic: true, controls: 1, other: 1, want: domainchangeguard.MixedChange},
		{name: "policy with equivalent controls", semantic: true, other: 0, controls: 0, want: domainchangeguard.PolicyProposal},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			change := domainchangeguard.NewChange(test.semantic, test.other, test.controls)
			require.Equal(t, test.want, change.Classification())
		})
	}
}
