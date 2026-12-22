package analysis

import domainpolicy "github.com/soulcodex/valado/internal/domain/policy"

// EdgeVerdict is the evaluator's typed decision for one verified direct
// dependency edge.
type EdgeVerdict uint8

const (
	EdgeAllowed EdgeVerdict = iota + 1
	EdgeDenied
	EdgeUnclassifiedTarget
)

func (v EdgeVerdict) String() string {
	switch v {
	case EdgeAllowed:
		return "allowed"
	case EdgeDenied:
		return "denied"
	case EdgeUnclassifiedTarget:
		return "unclassified-target"
	default:
		return "unknown"
	}
}

// EdgeDecision carries the verdict and the policy facts used to reach it.
// Callers that only need the verdict may use EdgeVerdict, while explainability
// evidence reads the same decision without re-evaluating policy.
type EdgeDecision struct {
	verdict        EdgeVerdict
	matchedTargets []domainpolicy.ComponentName
	capability     *domainpolicy.Capability
	exception      *domainpolicy.Exception
}

func (d EdgeDecision) Verdict() EdgeVerdict { return d.verdict }

// MatchedTargets returns the declared path components that classified a project
// target, or the exact-import component that classified an external
// dependency, in canonical component-name order.
func (d EdgeDecision) MatchedTargets() []domainpolicy.ComponentName {
	return append([]domainpolicy.ComponentName(nil), d.matchedTargets...)
}

// Capability returns the first capability, in canonical name order, whose
// package governed this edge. Its presence distinguishes capability evaluation
// from ordinary permission evaluation.
func (d EdgeDecision) Capability() (domainpolicy.Capability, bool) {
	if d.capability == nil {
		return domainpolicy.Capability{}, false
	}
	return *d.capability, true
}

// Exception returns the active exact exception that allowed the edge.
func (d EdgeDecision) Exception() (domainpolicy.Exception, bool) {
	if d.exception == nil {
		return domainpolicy.Exception{}, false
	}
	return *d.exception, true
}

// SourceDecision is the deterministic source-rule selection for one unit.
type SourceDecision struct {
	rule       domainpolicy.Rule
	context    domainpolicy.ContextValue
	matched    bool
	hasContext bool
	ambiguous  bool
}

// Rule returns the selected rule when exactly one rule matched.
func (d SourceDecision) Rule() (domainpolicy.Rule, bool) {
	if !d.matched || d.ambiguous {
		return domainpolicy.Rule{}, false
	}
	return d.rule, true
}

// RequiresCapabilities reports whether the selected rule references declared
// capabilities. It inspects rule references, not package members or actual
// uses. Unclassified and ambiguous decisions select no rule and report false.
func (d SourceDecision) RequiresCapabilities() bool {
	rule, ok := d.Rule()
	return ok && len(rule.Allow().Capabilities()) > 0
}

// Context returns the value captured by {context} in the winning source
// component, if any.
func (d SourceDecision) Context() (domainpolicy.ContextValue, bool) {
	if !d.matched || d.ambiguous || !d.hasContext {
		return domainpolicy.ContextValue{}, false
	}
	return d.context, true
}

// Ambiguous reports that more than one source rule is applicable to the unit.
func (d SourceDecision) Ambiguous() bool { return d.ambiguous }
