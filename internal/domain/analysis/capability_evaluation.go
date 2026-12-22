package analysis

import (
	"sort"

	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func (e *Evaluator) capabilitiesForEdge(rule domainpolicy.Rule, edge DependencyEdge) []domainpolicy.Capability {
	id := edge.Dependency().ID().String()
	names := rule.Allow().Capabilities()
	matched := make([]domainpolicy.Capability, 0, len(names))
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
func (e *Evaluator) EdgeCapability(rule domainpolicy.Rule, edge DependencyEdge) (domainpolicy.Capability, bool) {
	matched := e.capabilitiesForEdge(rule, edge)
	if len(matched) == 0 {
		return domainpolicy.Capability{}, false
	}
	return matched[0], true
}

func (e *Evaluator) decideCapabilityEdge(
	edge DependencyEdge,
	capabilities []domainpolicy.Capability,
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

func (e *Evaluator) edgeTargetComponents(edge DependencyEdge) []domainpolicy.ComponentName {
	switch edge.Dependency().Kind() {
	case DependencyProject:
		targetUnit, ok := edge.TargetUnit()
		if ok {
			return e.TargetComponents(targetUnit)
		}
	case DependencyExternal:
		if component, ok := e.ImportComponent(edge.Dependency().ID()); ok {
			return []domainpolicy.ComponentName{component}
		}
	}
	return nil
}

func (e *Evaluator) capabilityTargetMatchesEdge(
	edge DependencyEdge,
	capabilities []domainpolicy.Capability,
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

func capabilityDeclares(capabilities []domainpolicy.Capability, name string) bool {
	for _, capability := range capabilities {
		for _, function := range capability.Functions() {
			if function == name {
				return true
			}
		}
	}
	return false
}

// AssessCapabilities verifies each declared capability against resolved package
// evidence. It reports definite policy/adaptor mismatches only, while incomplete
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
	target domainpolicy.ComponentName,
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
	capability domainpolicy.Capability,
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
