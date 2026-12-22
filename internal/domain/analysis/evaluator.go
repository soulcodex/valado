package analysis

import (
	"time"

	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

// Evaluator answers pure policy questions about verified direct evidence. It
// performs no I/O and owns only immutable indexes derived from the plan.
type Evaluator struct {
	components        []domainpolicy.Component
	pathComponents    []domainpolicy.Component
	rulesByComponent  map[string][]domainpolicy.Rule
	allowedComponents map[string]map[string]struct{}
	exceptions        []domainpolicy.Exception
	capabilities      []domainpolicy.Capability
	capabilityByName  map[string]domainpolicy.Capability
}

// NewEvaluator indexes one immutable plan for deterministic evaluation.
// Exceptions are filtered to those active at now. The manifest compiler
// already rejects expired declarations, so the domain service stays correct for
// directly constructed plans too.
func NewEvaluator(plan domainpolicy.PolicyPlan, now time.Time) *Evaluator {
	components := plan.Components()
	rules := plan.Rules()

	evaluator := &Evaluator{
		components:        components,
		rulesByComponent:  make(map[string][]domainpolicy.Rule, len(components)),
		allowedComponents: make(map[string]map[string]struct{}, len(rules)),
		pathComponents:    make([]domainpolicy.Component, 0, len(components)),
		capabilities:      plan.Capabilities(),
		capabilityByName:  make(map[string]domainpolicy.Capability),
	}

	for _, capability := range evaluator.capabilities {
		evaluator.capabilityByName[capability.Name().String()] = capability
	}

	for _, component := range components {
		if component.IsExactImport() {
			continue
		}
		evaluator.pathComponents = append(evaluator.pathComponents, component)
	}
	firstParty := plan.FirstPartyComponents()

	for _, rule := range rules {
		key := rule.From().String()
		evaluator.rulesByComponent[key] = append(evaluator.rulesByComponent[key], rule)

		allowed := make(map[string]struct{})
		for _, ref := range rule.Allow().Components() {
			switch {
			case ref.IsAllFirstParty():
				for _, name := range firstParty {
					allowed[name.String()] = struct{}{}
				}
			case ref.IsSame():
				allowed[rule.From().String()] = struct{}{}
			default:
				allowed[ref.Component().String()] = struct{}{}
			}
		}
		evaluator.allowedComponents[rule.ID().String()] = allowed
	}

	for _, exception := range plan.Exceptions() {
		if exception.ActiveAt(now) {
			evaluator.exceptions = append(evaluator.exceptions, exception)
		}
	}
	return evaluator
}

// SelectSource chooses the single rule whose source component matches the unit.
// More than one applicable rule is reported as ambiguous rather than ordered.
func (e *Evaluator) SelectSource(unit domainpolicy.LogicalPath) SourceDecision {
	if unit.IsZero() {
		return SourceDecision{}
	}
	matched := make(map[string]struct{})
	for _, name := range e.SourceComponents(unit) {
		matched[name.String()] = struct{}{}
	}

	var (
		selected domainpolicy.Rule
		count    int
	)
	for _, component := range e.pathComponents {
		if _, ok := matched[component.Name().String()]; !ok {
			continue
		}
		for _, rule := range e.rulesByComponent[component.Name().String()] {
			selected = rule
			count++
		}
	}
	if count == 0 {
		return SourceDecision{}
	}
	if count > 1 {
		return SourceDecision{ambiguous: true}
	}
	decision := SourceDecision{rule: selected, matched: true}
	for _, component := range e.pathComponents {
		if component.Name().String() != selected.From().String() {
			continue
		}
		if context, ok := componentContext(component, unit); ok {
			decision.context = context
			decision.hasContext = true
		}
		break
	}
	return decision
}

// SourceComponents returns, in component-name order, the path components whose
// selectors match the source unit.
func (e *Evaluator) SourceComponents(unit domainpolicy.LogicalPath) []domainpolicy.ComponentName {
	if unit.IsZero() {
		return []domainpolicy.ComponentName{}
	}
	matched := make([]domainpolicy.ComponentName, 0)
	for _, component := range e.pathComponents {
		for _, selector := range component.Selectors() {
			if _, ok := selector.Match(unit); ok {
				matched = append(matched, component.Name())
				break
			}
		}
	}
	return matched
}

// TargetComponents returns, in component-name order, the path components whose
// selectors match a project target unit.
func (e *Evaluator) TargetComponents(target domainpolicy.LogicalPath) []domainpolicy.ComponentName {
	var matched []domainpolicy.ComponentName
	for _, component := range e.pathComponents {
		for _, selector := range component.Selectors() {
			if _, ok := selector.Match(target); ok {
				matched = append(matched, component.Name())
				break
			}
		}
	}
	return matched
}

// ImportComponent returns the exact-import component whose identity matches the
// dependency.
func (e *Evaluator) ImportComponent(id DependencyID) (domainpolicy.ComponentName, bool) {
	for _, component := range e.components {
		exactImport, ok := component.ExactImport()
		if !ok {
			continue
		}
		if exactImport.String() == id.String() {
			return component.Name(), true
		}
	}
	return domainpolicy.ComponentName{}, false
}

// SourceRule returns the rule declared by one component. A component without a
// rule has none.
func (e *Evaluator) SourceRule(component domainpolicy.ComponentName) (domainpolicy.Rule, bool) {
	rules := e.rulesByComponent[component.String()]
	if len(rules) == 0 {
		return domainpolicy.Rule{}, false
	}
	return rules[0], true
}

func componentContext(component domainpolicy.Component, unit domainpolicy.LogicalPath) (domainpolicy.ContextValue, bool) {
	for _, selector := range component.Selectors() {
		match, ok := selector.Match(unit)
		if !ok {
			continue
		}
		if context, ok := match.Context(); ok {
			return context, true
		}
	}
	return domainpolicy.ContextValue{}, false
}
