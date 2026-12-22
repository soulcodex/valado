package changeguard

import (
	"testing"

	"github.com/stretchr/testify/require"

	applicationpolicydiff "github.com/soulcodex/valado/internal/application/policydiff"
)

func TestResultPolicyShouldReturnIndependentNestedChanges(t *testing.T) {
	result := Result{
		policy: PolicyComparison{
			Path:       "config/valado.yaml",
			Comparable: true,
			Count:      2,
			Changes: []applicationpolicydiff.Change{
				{
					Action:   applicationpolicydiff.ActionChanged,
					Entity:   applicationpolicydiff.EntityCapability,
					Identity: "capability.go",
					Before: &applicationpolicydiff.Fragment{
						Capability: &applicationpolicydiff.CapabilityFragment{
							Name:      "go",
							Functions: []string{"example.com/module/pkg.Before"},
						},
					},
					After: &applicationpolicydiff.Fragment{
						Capability: &applicationpolicydiff.CapabilityFragment{
							Name:      "go",
							Functions: []string{"example.com/module/pkg.After"},
						},
					},
				},
				{
					Action:   applicationpolicydiff.ActionChanged,
					Entity:   applicationpolicydiff.EntityLimits,
					Identity: "limits.max_findings",
					Before: &applicationpolicydiff.Fragment{
						Limits: &applicationpolicydiff.LimitsFragment{MaxFindings: 100},
					},
					After: &applicationpolicydiff.Fragment{
						Limits: &applicationpolicydiff.LimitsFragment{MaxFindings: 200},
					},
				},
			},
		},
	}

	returned := result.Policy()
	require.Len(t, returned.Changes, 2)
	returned.Changes[0].Before.Capability.Functions[0] = "example.com/mutated/pkg.Before"
	returned.Changes[0].After.Capability.Functions[0] = "example.com/mutated/pkg.After"
	returned.Changes[1].Before.Limits.MaxFindings = 999
	returned.Changes[1].After.Limits.MaxFindings = 888

	reread := result.Policy()
	require.Equal(t, []string{"example.com/module/pkg.Before"}, reread.Changes[0].Before.Capability.Functions)
	require.Equal(t, []string{"example.com/module/pkg.After"}, reread.Changes[0].After.Capability.Functions)
	require.Equal(t, 100, reread.Changes[1].Before.Limits.MaxFindings)
	require.Equal(t, 200, reread.Changes[1].After.Limits.MaxFindings)
}
