package analysis

import (
	"time"

	"github.com/soulcodex/valado/internal/domain/policy"
)

// EdgeVerdict is the evaluator's typed decision for one verified direct
// dependency edge.
type EdgeVerdict uint8

const (
	EdgeAllowed EdgeVerdict = iota + 1
	EdgeDenied
	EdgeUnclassifiedTarget
)

// SourceDecision is the deterministic source-rule selection for one unit.
type SourceDecision struct {
	rule    policy.Rule
	matched bool
	tied    bool
}

// Rule returns the selected rule when exactly one highest-priority rule
// matched.
func (d SourceDecision) Rule() (policy.Rule, bool) {
	if !d.matched || d.tied {
		return policy.Rule{}, false
	}
	return d.rule, true
}

// Tied reports that more than one component supplied a top-priority rule.
func (d SourceDecision) Tied() bool { return d.tied }

// Evaluator answers pure policy questions about verified direct evidence. It
// performs no I/O and owns only immutable indexes derived from the plan.
type Evaluator struct {
	components        []policy.Component
	pathComponents    []policy.Component
	rulesByComponent  map[string][]policy.Rule
	allowedComponents map[string]map[string]struct{}
	exceptions        []policy.Exception
}

// NewEvaluator indexes one immutable plan for deterministic evaluation.
// Exceptions are filtered to those active at now; the manifest compiler
// already rejects expired declarations, so the domain service stays correct for
// directly constructed plans too.
func NewEvaluator(plan policy.PolicyPlan, now time.Time) *Evaluator {
	components := plan.Components()
	rules := plan.Rules()

	evaluator := &Evaluator{
		components:        components,
		rulesByComponent:  make(map[string][]policy.Rule, len(components)),
		allowedComponents: make(map[string]map[string]struct{}, len(rules)),
		pathComponents:    make([]policy.Component, 0, len(components)),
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

// SelectSource chooses the single highest-priority rule whose source component
// matches the unit. A tie between components is reported instead of guessed.
func (e *Evaluator) SelectSource(unit policy.LogicalPath) SourceDecision {
	if unit.IsZero() {
		return SourceDecision{}
	}
	matched := make(map[string]struct{})
	for _, component := range e.pathComponents {
		for _, selector := range component.Selectors() {
			if _, ok := selector.Match(unit); ok {
				matched[component.Name().String()] = struct{}{}
				break
			}
		}
	}

	var (
		selected   policy.Rule
		found      bool
		top        int
		topMatches int
	)
	for _, component := range e.pathComponents {
		if _, ok := matched[component.Name().String()]; !ok {
			continue
		}
		for _, rule := range e.rulesByComponent[component.Name().String()] {
			switch {
			case !found || rule.Priority() > top:
				selected = rule
				found = true
				top = rule.Priority()
				topMatches = 1
			case rule.Priority() == top:
				topMatches++
			}
		}
	}
	if !found {
		return SourceDecision{}
	}
	if topMatches > 1 {
		return SourceDecision{tied: true}
	}
	return SourceDecision{rule: selected, matched: true}
}

// Evaluate classifies one verified direct dependency edge against the selected
// rule. Callers must not evaluate edges for tied or unclassified units.
func (e *Evaluator) Evaluate(source SourceDecision, edge DependencyEdge) EdgeVerdict {
	rule, ok := source.Rule()
	if !ok {
		return EdgeDenied
	}
	allow := rule.Allow()
	kinds := allow.Kinds()
	allowed := false

	switch edge.Dependency().Kind() {
	case DependencyProject:
		targetUnit, ok := edge.TargetUnit()
		if !ok {
			return EdgeDenied
		}
		matched := e.matchProjectTarget(targetUnit)
		if len(matched) == 0 {
			return EdgeUnclassifiedTarget
		}
		if e.targetAllowed(rule, matched) && kindFilterAllows(kinds, DependencyProject) {
			allowed = true
		}
	case DependencyExternal:
		component, ok := e.matchExternalTarget(edge.Dependency().ID())
		if ok {
			_, permitted := e.allowedComponents[rule.ID().String()][component.String()]
			allowed = permitted && kindFilterAllows(kinds, DependencyExternal)
		}
	case DependencyStandardLibrary:
		allowed = kindGrantAllows(kinds, policy.AllowedKindStandardLibrary)
	}

	if allowed {
		return EdgeAllowed
	}
	if e.hasActiveException(rule.From(), edge.Dependency()) {
		return EdgeAllowed
	}
	return EdgeDenied
}

func (e *Evaluator) matchProjectTarget(target policy.LogicalPath) []policy.ComponentName {
	var matched []policy.ComponentName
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

func (e *Evaluator) matchExternalTarget(id DependencyID) (policy.ComponentName, bool) {
	for _, component := range e.components {
		exactImport, ok := component.ExactImport()
		if !ok {
			continue
		}
		if exactImport.String() == id.String() {
			return component.Name(), true
		}
	}
	return policy.ComponentName{}, false
}

func (e *Evaluator) targetAllowed(rule policy.Rule, matched []policy.ComponentName) bool {
	allowed := e.allowedComponents[rule.ID().String()]
	for _, name := range matched {
		if _, ok := allowed[name.String()]; ok {
			return true
		}
	}
	return false
}

func (e *Evaluator) hasActiveException(source policy.ComponentName, dependency Dependency) bool {
	for _, exception := range e.exceptions {
		if exception.Source() != source {
			continue
		}
		if exception.Dependency().String() == dependency.ID().String() {
			return true
		}
	}
	return false
}

func kindFilterAllows(kinds []policy.AllowedKind, dependency DependencyKind) bool {
	if len(kinds) == 0 {
		return true
	}
	return kindGrantAllows(kinds, policy.AllowedKind(dependency.String()))
}

func kindGrantAllows(kinds []policy.AllowedKind, want policy.AllowedKind) bool {
	for _, kind := range kinds {
		if kind == want {
			return true
		}
	}
	return false
}
