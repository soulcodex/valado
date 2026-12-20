// Package capabilitycompat owns the shared compatibility predicate for policy
// capabilities when the selected adapter cannot resolve them.
package capabilitycompat

import (
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

// RequiresResolution reports whether a source decision selects a rule that
// references capabilities. Ambiguous and unclassified decisions select no rule.
func RequiresResolution(decision domainanalysis.SourceDecision) bool {
	rule, ok := decision.Rule()
	return ok && len(rule.Allow().Capabilities()) > 0
}

// AnyObservedRequiresResolution reports whether any observed source unit selects
// a rule that references capabilities. Callers supply the complete verified
// source roster rather than bounded report or finding subsets.
func AnyObservedRequiresResolution(
	evaluator *domainanalysis.Evaluator,
	units []policy.LogicalPath,
) bool {
	for _, unit := range units {
		if RequiresResolution(evaluator.SelectSource(unit)) {
			return true
		}
	}
	return false
}
