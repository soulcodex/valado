package analysis

import (
	"sort"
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
	matchedTargets []policy.ComponentName
	capability     *policy.Capability
	exception      *policy.Exception
}

func (d EdgeDecision) Verdict() EdgeVerdict { return d.verdict }

// MatchedTargets returns the declared path components that classified a project
// target, or the exact-import component that classified an external
// dependency, in canonical component-name order.
func (d EdgeDecision) MatchedTargets() []policy.ComponentName {
	return append([]policy.ComponentName(nil), d.matchedTargets...)
}

// Capability returns the first capability, in canonical name order, whose
// package governed this edge. Its presence distinguishes capability evaluation
// from ordinary permission evaluation.
func (d EdgeDecision) Capability() (policy.Capability, bool) {
	if d.capability == nil {
		return policy.Capability{}, false
	}
	return *d.capability, true
}

// Exception returns the active exact exception that allowed the edge.
func (d EdgeDecision) Exception() (policy.Exception, bool) {
	if d.exception == nil {
		return policy.Exception{}, false
	}
	return *d.exception, true
}

// SourceDecision is the deterministic source-rule selection for one unit.
type SourceDecision struct {
	rule       policy.Rule
	context    policy.ContextValue
	matched    bool
	hasContext bool
	tied       bool
}

// Rule returns the selected rule when exactly one highest-priority rule
// matched.
func (d SourceDecision) Rule() (policy.Rule, bool) {
	if !d.matched || d.tied {
		return policy.Rule{}, false
	}
	return d.rule, true
}

// Context returns the value captured by {context} in the winning source
// component, if any.
func (d SourceDecision) Context() (policy.ContextValue, bool) {
	if !d.matched || d.tied || !d.hasContext {
		return policy.ContextValue{}, false
	}
	return d.context, true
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
	capabilities      []policy.Capability
	capabilityByName  map[string]policy.Capability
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
		capabilities:      plan.Capabilities(),
		capabilityByName:  make(map[string]policy.Capability),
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

// SelectSource chooses the single highest-priority rule whose source component
// matches the unit. A tie between components is reported instead of guessed.
func (e *Evaluator) SelectSource(unit policy.LogicalPath) SourceDecision {
	if unit.IsZero() {
		return SourceDecision{}
	}
	matched := make(map[string]struct{})
	for _, name := range e.SourceComponents(unit) {
		matched[name.String()] = struct{}{}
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
func (e *Evaluator) SourceComponents(unit policy.LogicalPath) []policy.ComponentName {
	if unit.IsZero() {
		return []policy.ComponentName{}
	}
	matched := make([]policy.ComponentName, 0)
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
func (e *Evaluator) TargetComponents(target policy.LogicalPath) []policy.ComponentName {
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

// ImportComponent returns the exact-import component whose identity matches the
// dependency.
func (e *Evaluator) ImportComponent(id DependencyID) (policy.ComponentName, bool) {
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

// SourceRule returns the unique highest-priority rule declared by one
// component. A component without a rule, or with a top-priority tie, has none.
func (e *Evaluator) SourceRule(component policy.ComponentName) (policy.Rule, bool) {
	var (
		selected policy.Rule
		found    bool
		top      int
		count    int
	)
	for _, rule := range e.rulesByComponent[component.String()] {
		switch {
		case !found || rule.Priority() > top:
			selected = rule
			found = true
			top = rule.Priority()
			count = 1
		case rule.Priority() == top:
			count++
		}
	}
	if !found || count > 1 {
		return policy.Rule{}, false
	}
	return selected, true
}

func componentContext(component policy.Component, unit policy.LogicalPath) (policy.ContextValue, bool) {
	for _, selector := range component.Selectors() {
		match, ok := selector.Match(unit)
		if !ok {
			continue
		}
		if context, ok := match.Context(); ok {
			return context, true
		}
	}
	return policy.ContextValue{}, false
}

// Evaluate classifies one verified direct dependency edge against the selected
// rule. Callers must not evaluate edges for tied or unclassified units.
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
	var matched []policy.ComponentName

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
			matched = []policy.ComponentName{component}
			_, permitted := e.allowedComponents[rule.ID().String()][component.String()]
			allowed = permitted && kindFilterAllows(kinds, DependencyExternal)
		}
	case DependencyStandardLibrary:
		allowed = kindGrantAllows(kinds, policy.AllowedKindStandardLibrary)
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

func (e *Evaluator) capabilitiesForEdge(rule policy.Rule, edge DependencyEdge) []policy.Capability {
	id := edge.Dependency().ID().String()
	names := rule.Allow().Capabilities()
	matched := make([]policy.Capability, 0, len(names))
	for _, name := range names {
		capability, ok := e.capabilityByName[name.String()]
		if !ok {
			continue
		}
		if capability.Package().String() == id {
			matched = append(matched, capability)
		}
	}
	return matched
}

// EdgeCapability returns the first capability of the selected rule whose
// package is the edge dependency, in canonical capability-name order.
func (e *Evaluator) EdgeCapability(rule policy.Rule, edge DependencyEdge) (policy.Capability, bool) {
	matched := e.capabilitiesForEdge(rule, edge)
	if len(matched) == 0 {
		return policy.Capability{}, false
	}
	return matched[0], true
}

func (e *Evaluator) decideCapabilityEdge(
	edge DependencyEdge,
	capabilities []policy.Capability,
	uses []CapabilityUse,
) EdgeDecision {
	matched := e.edgeTargetComponents(edge)
	capability := capabilities[0]
	decision := EdgeDecision{
		verdict:        EdgeDenied,
		matchedTargets: matched,
		capability:     &capability,
	}
	if !e.capabilityTargetMatchesEdge(edge, capabilities) {
		if edge.Dependency().Kind() == DependencyProject && len(matched) == 0 {
			if _, ok := edge.TargetUnit(); ok {
				decision.verdict = EdgeUnclassifiedTarget
			}
		}
		return decision
	}

	qualifying := false
	for _, use := range uses {
		if use.Package().String() != edge.Dependency().ID().String() {
			continue
		}
		if use.Kind() != CapabilityObjectFunction {
			return decision
		}
		if !capabilityDeclares(capabilities, use.Name()) {
			return decision
		}
		qualifying = true
	}
	if !qualifying {
		return decision
	}
	decision.verdict = EdgeAllowed
	return decision
}

func (e *Evaluator) edgeTargetComponents(edge DependencyEdge) []policy.ComponentName {
	switch edge.Dependency().Kind() {
	case DependencyProject:
		targetUnit, ok := edge.TargetUnit()
		if ok {
			return e.TargetComponents(targetUnit)
		}
	case DependencyExternal:
		if component, ok := e.ImportComponent(edge.Dependency().ID()); ok {
			return []policy.ComponentName{component}
		}
	}
	return nil
}

func (e *Evaluator) capabilityTargetMatchesEdge(
	edge DependencyEdge,
	capabilities []policy.Capability,
) bool {
	switch edge.Dependency().Kind() {
	case DependencyProject:
		targetUnit, ok := edge.TargetUnit()
		if !ok {
			return false
		}
		matchedComponents := e.TargetComponents(targetUnit)
		for _, capability := range capabilities {
			for _, component := range matchedComponents {
				if component.String() == capability.Target().String() {
					return true
				}
			}
		}
		return false
	case DependencyExternal, DependencyStandardLibrary:
		component, ok := e.ImportComponent(edge.Dependency().ID())
		if !ok {
			return false
		}
		for _, capability := range capabilities {
			if component.String() == capability.Target().String() {
				return true
			}
		}
		return false
	default:
		return false
	}
}

func capabilityDeclares(capabilities []policy.Capability, name string) bool {
	for _, capability := range capabilities {
		for _, function := range capability.Functions() {
			if function == name {
				return true
			}
		}
	}
	return false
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

func (e *Evaluator) activeException(
	source policy.ComponentName,
	dependency Dependency,
) (policy.Exception, bool) {
	for _, exception := range e.exceptions {
		if exception.Source() != source {
			continue
		}
		if exception.Dependency().String() == dependency.ID().String() {
			return exception, true
		}
	}
	return policy.Exception{}, false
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

// AssessCapabilities verifies each declared capability against resolved package
// evidence. It reports definite policy/adaptor mismatches only; incomplete
// source evidence is the caller's responsibility.
func (e *Evaluator) AssessCapabilities(packages []CapabilityPackage) []CapabilityIssue {
	grouped := make(map[string][]CapabilityPackage, len(packages))
	for _, capabilityPackage := range packages {
		key := capabilityPackage.Package().String()
		grouped[key] = append(grouped[key], capabilityPackage)
	}

	issues := make([]CapabilityIssue, 0)
	for _, capability := range e.capabilities {
		candidates := grouped[capability.Package().String()]
		switch {
		case len(candidates) == 0:
			issues = append(issues, CapabilityIssue{
				capability: capability,
				kind:       CapabilityIssuePackageMissing,
			})
			continue
		case len(candidates) > 1:
			issues = append(issues, CapabilityIssue{
				capability: capability,
				kind:       CapabilityIssuePackageAmbiguous,
			})
			continue
		}
		candidate := candidates[0]
		if !e.capabilityTargetMatches(candidate, capability.Target()) {
			issues = append(issues, CapabilityIssue{
				capability: capability,
				kind:       CapabilityIssueTargetMismatch,
			})
			continue
		}
		if issue, found := capabilityMemberIssue(candidate, capability); found {
			issues = append(issues, issue)
		}
	}
	sort.Slice(issues, func(i, j int) bool {
		left, right := issues[i], issues[j]
		if left.capability.Name().String() != right.capability.Name().String() {
			return left.capability.Name().String() < right.capability.Name().String()
		}
		if left.kind != right.kind {
			return left.kind < right.kind
		}
		return left.member < right.member
	})
	return issues
}

func (e *Evaluator) capabilityTargetMatches(
	candidate CapabilityPackage,
	target policy.ComponentName,
) bool {
	switch candidate.Dependency().Kind() {
	case DependencyProject:
		targetUnit, ok := candidate.TargetUnit()
		if !ok {
			return false
		}
		for _, component := range e.TargetComponents(targetUnit) {
			if component.String() == target.String() {
				return true
			}
		}
		return false
	case DependencyExternal, DependencyStandardLibrary:
		for _, component := range e.components {
			if component.Name().String() != target.String() {
				continue
			}
			exactImport, ok := component.ExactImport()
			return ok && exactImport.String() == candidate.Package().String()
		}
		return false
	default:
		return false
	}
}

func capabilityMemberIssue(
	candidate CapabilityPackage,
	capability policy.Capability,
) (CapabilityIssue, bool) {
	for _, function := range capability.Functions() {
		member, ok := candidate.Member(function)
		if !ok {
			return CapabilityIssue{
				capability: capability,
				kind:       CapabilityIssueMemberMissing,
				member:     function,
			}, true
		}
		if member.Kind() != CapabilityObjectFunction {
			return CapabilityIssue{
				capability: capability,
				kind:       CapabilityIssueMemberNotFunction,
				member:     function,
			}, true
		}
	}
	return CapabilityIssue{}, false
}
