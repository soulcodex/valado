package check

import (
	"sort"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func ruleExplanation(rule domainpolicy.Rule) RuleExplanation {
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
		kind:           rule.Kind(),
		allowedTargets: targets,
		allowedKinds:   allow.Kinds(),
	}
}

func targetRefText(ref domainpolicy.TargetRef) string {
	switch {
	case ref.IsAllFirstParty():
		return "*"
	case ref.IsSame():
		return "same(" + ref.Component().String() + ")"
	default:
		return ref.Component().String()
	}
}

func capabilityExplanation(capability domainpolicy.Capability) CapabilityExplanation {
	return CapabilityExplanation{
		name:      capability.Name(),
		target:    capability.Target(),
		pkg:       capability.Package(),
		functions: capability.Functions(),
	}
}

func exceptionExplanation(exception domainpolicy.Exception) ExceptionExplanation {
	return ExceptionExplanation{id: exception.ID(), expiresOn: exception.ExpiresOn()}
}

func contextExplanation(plan domainpolicy.PolicyPlan, value domainpolicy.ContextValue) ContextExplanation {
	contexts := plan.Contexts()
	return ContextExplanation{
		value:        value,
		declaredMode: contexts.IsDeclared(),
		declared:     contexts.IsDeclared() && contexts.Declares(value),
	}
}

func (e *evaluation) sourceExplanation(
	evaluator *domainanalysis.Evaluator,
	unit domainpolicy.LogicalPath,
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
