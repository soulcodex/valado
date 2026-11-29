package check

import (
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

// Explanation describes the selected source rule, target classification, and
// the exact evaluator decision that produced a finding.
type Explanation struct {
	sourceUnit       *policy.LogicalPath
	sourceComponents []policy.ComponentName
	rule             *RuleExplanation
	target           *TargetExplanation
	decision         *DecisionExplanation
	context          *ContextExplanation
}

// SourceUnit returns the source unit that produced the finding when known.
func (e Explanation) SourceUnit() (policy.LogicalPath, bool) {
	if e.sourceUnit == nil {
		return policy.LogicalPath{}, false
	}
	return *e.sourceUnit, true
}

// SourceComponents returns the declared path components that matched the source
// unit, in canonical name order.
func (e Explanation) SourceComponents() []policy.ComponentName {
	return append([]policy.ComponentName(nil), e.sourceComponents...)
}

// Rule returns the selected source rule when one exists.
func (e Explanation) Rule() (RuleExplanation, bool) {
	if e.rule == nil {
		return RuleExplanation{}, false
	}
	return *e.rule, true
}

// Target returns dependency target classification when the finding is about a
// dependency edge.
func (e Explanation) Target() (TargetExplanation, bool) {
	if e.target == nil {
		return TargetExplanation{}, false
	}
	return *e.target, true
}

// Decision returns the typed permission, exception, or capability decision
// when the finding is about a dependency edge.
func (e Explanation) Decision() (DecisionExplanation, bool) {
	if e.decision == nil {
		return DecisionExplanation{}, false
	}
	return *e.decision, true
}

// Context returns observed context evidence when one participated.
func (e Explanation) Context() (ContextExplanation, bool) {
	if e.context == nil {
		return ContextExplanation{}, false
	}
	return *e.context, true
}

func (e Explanation) IsZero() bool {
	return e.sourceUnit == nil && len(e.sourceComponents) == 0 && e.rule == nil &&
		e.target == nil && e.decision == nil && e.context == nil
}

// RuleExplanation is the selected source rule and its safe permission surface.
type RuleExplanation struct {
	id             policy.RuleID
	component      policy.ComponentName
	priority       int
	kind           policy.RuleKind
	allowedTargets []string
	allowedKinds   []policy.AllowedKind
}

func (r RuleExplanation) ID() policy.RuleID { return r.id }

func (r RuleExplanation) Component() policy.ComponentName { return r.component }

func (r RuleExplanation) Priority() int { return r.priority }

func (r RuleExplanation) Kind() policy.RuleKind { return r.kind }

func (r RuleExplanation) AllowedTargets() []string {
	return append([]string(nil), r.allowedTargets...)
}

func (r RuleExplanation) AllowedKinds() []policy.AllowedKind {
	return append([]policy.AllowedKind(nil), r.allowedKinds...)
}

// TargetExplanation is the dependency kind and any components that classified
// its target.
type TargetExplanation struct {
	unit       *policy.LogicalPath
	kind       domainanalysis.DependencyKind
	components []policy.ComponentName
}

func (t TargetExplanation) Unit() (policy.LogicalPath, bool) {
	if t.unit == nil {
		return policy.LogicalPath{}, false
	}
	return *t.unit, true
}

func (t TargetExplanation) Kind() domainanalysis.DependencyKind { return t.kind }

func (t TargetExplanation) Components() []policy.ComponentName {
	return append([]policy.ComponentName(nil), t.components...)
}

// DecisionExplanation carries the evaluator verdict and any capability or
// exception that actually participated.
type DecisionExplanation struct {
	verdict    domainanalysis.EdgeVerdict
	capability *CapabilityExplanation
	exception  *ExceptionExplanation
}

func (d DecisionExplanation) Verdict() domainanalysis.EdgeVerdict { return d.verdict }

func (d DecisionExplanation) Capability() (CapabilityExplanation, bool) {
	if d.capability == nil {
		return CapabilityExplanation{}, false
	}
	return *d.capability, true
}

func (d DecisionExplanation) Exception() (ExceptionExplanation, bool) {
	if d.exception == nil {
		return ExceptionExplanation{}, false
	}
	return *d.exception, true
}

// CapabilityExplanation is the declared capability that governed an edge.
type CapabilityExplanation struct {
	name      policy.CapabilityName
	target    policy.ComponentName
	pkg       policy.DependencyRef
	functions []string
}

func (c CapabilityExplanation) Name() policy.CapabilityName { return c.name }

func (c CapabilityExplanation) Target() policy.ComponentName { return c.target }

func (c CapabilityExplanation) Package() policy.DependencyRef { return c.pkg }

func (c CapabilityExplanation) Functions() []string {
	return append([]string(nil), c.functions...)
}

// ExceptionExplanation is the active exact exception that allowed an edge.
type ExceptionExplanation struct {
	id        policy.ExceptionID
	expiresOn string
}

func (e ExceptionExplanation) ID() policy.ExceptionID { return e.id }

func (e ExceptionExplanation) ExpiresOn() string { return e.expiresOn }

// ContextExplanation is one observed context value and its declaration mode.
type ContextExplanation struct {
	value        policy.ContextValue
	declaredMode bool
	declared     bool
}

func (c ContextExplanation) Value() policy.ContextValue { return c.value }

// DeclaredMode reports whether the policy used declared context values rather
// than inference.
func (c ContextExplanation) DeclaredMode() bool { return c.declaredMode }

// Declared reports exact membership when DeclaredMode is true.
func (c ContextExplanation) Declared() bool { return c.declared }
