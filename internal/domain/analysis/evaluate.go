package analysis

import domainpolicy "github.com/soulcodex/valado/internal/domain/policy"

// Evaluate classifies one verified direct dependency edge against the selected
// rule. Callers must not evaluate edges for ambiguous or unclassified units.
func (e *Evaluator) Evaluate(source SourceDecision, edge DependencyEdge) EdgeVerdict {
	return e.EvaluateWithCapability(source, edge, nil)
}

// EvaluateWithCapability classifies one edge while honoring a rule's declared
// function capabilities. A dependency on a capability's package is decided only
// by the direct object references recorded for that source unit.
func (e *Evaluator) EvaluateWithCapability(
	source SourceDecision,
	edge DependencyEdge,
	uses []CapabilityUse,
) EdgeVerdict {
	return e.DecideWithCapability(source, edge, uses).Verdict()
}

// DecideWithCapability classifies one edge and retains the typed facts used by
// the verdict so callers can explain the same decision without approximating it.
func (e *Evaluator) DecideWithCapability(
	source SourceDecision,
	edge DependencyEdge,
	uses []CapabilityUse,
) EdgeDecision {
	rule, ok := source.Rule()
	if !ok {
		return EdgeDecision{verdict: EdgeDenied}
	}
	capabilities := e.capabilitiesForEdge(rule, edge)
	if len(capabilities) == 0 {
		return e.decideOrdinary(source, edge)
	}
	return e.decideCapabilityEdge(edge, capabilities, uses)
}

func (e *Evaluator) decideOrdinary(source SourceDecision, edge DependencyEdge) EdgeDecision {
	rule, ok := source.Rule()
	if !ok {
		return EdgeDecision{verdict: EdgeDenied}
	}
	allow := rule.Allow()
	kinds := allow.Kinds()
	allowed := false
	var matched []domainpolicy.ComponentName

	switch edge.Dependency().Kind() {
	case DependencyProject:
		targetUnit, ok := edge.TargetUnit()
		if !ok {
			return EdgeDecision{verdict: EdgeDenied}
		}
		matched = e.TargetComponents(targetUnit)
		if len(matched) == 0 {
			return EdgeDecision{verdict: EdgeUnclassifiedTarget}
		}
		if e.targetAllowed(rule, matched) && kindFilterAllows(kinds, DependencyProject) {
			allowed = true
		}
	case DependencyExternal:
		component, ok := e.ImportComponent(edge.Dependency().ID())
		if ok {
			matched = []domainpolicy.ComponentName{component}
			_, permitted := e.allowedComponents[rule.ID().String()][component.String()]
			allowed = permitted && kindFilterAllows(kinds, DependencyExternal)
		}
	case DependencyStandardLibrary:
		allowed = kindGrantAllows(kinds, domainpolicy.AllowedKindStandardLibrary)
	}

	if allowed {
		return EdgeDecision{verdict: EdgeAllowed, matchedTargets: matched}
	}
	if exception, ok := e.activeException(rule.From(), edge.Dependency()); ok {
		return EdgeDecision{
			verdict:        EdgeAllowed,
			matchedTargets: matched,
			exception:      &exception,
		}
	}
	return EdgeDecision{verdict: EdgeDenied, matchedTargets: matched}
}

func (e *Evaluator) targetAllowed(rule domainpolicy.Rule, matched []domainpolicy.ComponentName) bool {
	allowed := e.allowedComponents[rule.ID().String()]
	for _, name := range matched {
		if _, ok := allowed[name.String()]; ok {
			return true
		}
	}
	return false
}

func (e *Evaluator) activeException(
	source domainpolicy.ComponentName,
	dependency Dependency,
) (domainpolicy.Exception, bool) {
	for _, exception := range e.exceptions {
		if exception.Source() != source {
			continue
		}
		if exception.Dependency().String() == dependency.ID().String() {
			return exception, true
		}
	}
	return domainpolicy.Exception{}, false
}

func kindFilterAllows(kinds []domainpolicy.AllowedKind, dependency DependencyKind) bool {
	if len(kinds) == 0 {
		return true
	}
	return kindGrantAllows(kinds, domainpolicy.AllowedKind(dependency.String()))
}

func kindGrantAllows(kinds []domainpolicy.AllowedKind, want domainpolicy.AllowedKind) bool {
	for _, kind := range kinds {
		if kind == want {
			return true
		}
	}
	return false
}
