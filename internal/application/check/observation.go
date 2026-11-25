package check

import (
	"sort"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

// Execution is one complete shared check run plus an optional observation for a
// requested finding ID. The observation is released only for a completed
// violation result; incomplete or invalid evidence never becomes explanation.
type Execution struct {
	result      Result
	observation *Observation
}

// Result returns the ordinary check result for the same run.
func (e Execution) Result() Result { return e.result }

// Observation returns the targeted finding and its policy evidence when the run
// completed with ordinary violations and the requested ID was observed.
func (e Execution) Observation() (Observation, bool) {
	if e.observation == nil || e.result.State() != domainanalysis.StateViolation {
		return Observation{}, false
	}
	return *e.observation, true
}

// Observation is one finding matched by stable ID during a complete run.
type Observation struct {
	finding     Finding
	explanation Explanation
}

// Finding returns the matched finding with its canonical location.
func (o Observation) Finding() Finding { return o.finding }

// Explanation returns the safe policy evidence for the matched finding.
func (o Observation) Explanation() Explanation { return o.explanation }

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

func ruleExplanation(rule policy.Rule) RuleExplanation {
	allow := rule.Allow()
	components := allow.Components()
	targets := make([]string, 0, len(components))
	for _, ref := range components {
		targets = append(targets, targetRefText(ref))
	}
	sort.Strings(targets)
	return RuleExplanation{
		id:             rule.ID(),
		component:      rule.From(),
		priority:       rule.Priority(),
		kind:           rule.Kind(),
		allowedTargets: targets,
		allowedKinds:   allow.Kinds(),
	}
}

func targetRefText(ref policy.TargetRef) string {
	switch {
	case ref.IsAllFirstParty():
		return "*"
	case ref.IsSame():
		return "same(" + ref.Component().String() + ")"
	default:
		return ref.Component().String()
	}
}

func capabilityExplanation(capability policy.Capability) CapabilityExplanation {
	return CapabilityExplanation{
		name:      capability.Name(),
		target:    capability.Target(),
		pkg:       capability.Package(),
		functions: capability.Functions(),
	}
}

func exceptionExplanation(exception policy.Exception) ExceptionExplanation {
	return ExceptionExplanation{id: exception.ID(), expiresOn: exception.ExpiresOn()}
}

func contextExplanation(plan policy.PolicyPlan, value policy.ContextValue) ContextExplanation {
	contexts := plan.Contexts()
	return ContextExplanation{
		value:        value,
		declaredMode: contexts.IsDeclared(),
		declared:     contexts.IsDeclared() && contexts.Declares(value),
	}
}

func (e *evaluation) sourceExplanation(
	evaluator *domainanalysis.Evaluator,
	unit policy.LogicalPath,
	decision domainanalysis.SourceDecision,
) Explanation {
	explanation := Explanation{
		sourceComponents: evaluator.SourceComponents(unit),
	}
	if !unit.IsZero() {
		source := unit
		explanation.sourceUnit = &source
	}
	if rule, ok := decision.Rule(); ok {
		value := ruleExplanation(rule)
		explanation.rule = &value
	}
	if value, ok := decision.Context(); ok {
		context := contextExplanation(e.plan, value)
		explanation.context = &context
	}
	return explanation
}

func (e *evaluation) edgeExplanation(
	evaluator *domainanalysis.Evaluator,
	source domainanalysis.SourceDecision,
	edge domainanalysis.DependencyEdge,
	decision domainanalysis.EdgeDecision,
) Explanation {
	explanation := e.sourceExplanation(evaluator, edge.SourceUnit(), source)
	target := TargetExplanation{
		kind:       edge.Dependency().Kind(),
		components: decision.MatchedTargets(),
	}
	if unit, ok := edge.TargetUnit(); ok {
		value := unit
		target.unit = &value
	}
	explanation.target = &target

	verdict := DecisionExplanation{verdict: decision.Verdict()}
	if capability, ok := decision.Capability(); ok {
		value := capabilityExplanation(capability)
		verdict.capability = &value
	}
	if exception, ok := decision.Exception(); ok {
		value := exceptionExplanation(exception)
		verdict.exception = &value
	}
	explanation.decision = &verdict
	return explanation
}

func (e *evaluation) observe(finding domainanalysis.Finding, explanation Explanation) {
	if e.target == nil || finding.ID() != *e.target {
		return
	}
	if e.observation == nil {
		converted := findingFromDomain(finding)
		e.observation = &Observation{finding: converted, explanation: explanation}
		return
	}
	candidate := findingFromDomain(finding)
	if observationLess(candidate, e.observation.finding) {
		e.observation.finding = candidate
		e.observation.explanation = explanation
	}
}

func observationLess(candidate, current Finding) bool {
	candidatePath, candidateLine, candidateColumn, candidateLocated := observationLocation(candidate)
	currentPath, currentLine, currentColumn, currentLocated := observationLocation(current)
	if candidateLocated != currentLocated {
		return candidateLocated
	}
	if candidateLocated {
		if candidatePath != currentPath {
			return candidatePath < currentPath
		}
		if candidateLine != currentLine {
			return candidateLine < currentLine
		}
		if candidateColumn != currentColumn {
			return candidateColumn < currentColumn
		}
	}
	candidateUnit := findingSourceUnit(candidate)
	currentUnit := findingSourceUnit(current)
	return candidateUnit < currentUnit
}

func observationLocation(finding Finding) (string, int, int, bool) {
	location, ok := finding.Location()
	if !ok {
		return "", 0, 0, false
	}
	return location.Path().String(), location.Line(), location.Column(), true
}

func findingSourceUnit(finding Finding) string {
	unit, ok := finding.Subject().SourceUnit()
	if !ok {
		return ""
	}
	return unit.String()
}
