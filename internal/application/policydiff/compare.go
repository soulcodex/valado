package policydiff

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"

	"github.com/soulcodex/valado/internal/domain/policy"
)

func comparePlans(base, candidate policy.PolicyPlan) []Change {
	baseSemantic := base.Semantic()
	candidateSemantic := candidate.Semantic()
	changes := make([]Change, 0)

	if baseSemantic.Limits.MaxFindings != candidateSemantic.Limits.MaxFindings {
		changes = append(changes, Change{
			Action:   ActionChanged,
			Entity:   EntityLimits,
			Identity: "limits",
			Before:   &Fragment{Limits: &LimitsFragment{MaxFindings: baseSemantic.Limits.MaxFindings}},
			After:    &Fragment{Limits: &LimitsFragment{MaxFindings: candidateSemantic.Limits.MaxFindings}},
		})
	}
	if baseSemantic.Contexts.Mode != candidateSemantic.Contexts.Mode ||
		!equalStrings(baseSemantic.Contexts.Values, candidateSemantic.Contexts.Values) {
		changes = append(changes, Change{
			Action:   ActionChanged,
			Entity:   EntityContexts,
			Identity: "contexts",
			Before:   &Fragment{Contexts: contextsFragment(baseSemantic.Contexts)},
			After:    &Fragment{Contexts: contextsFragment(candidateSemantic.Contexts)},
		})
	}
	changes = append(changes, compareComponents(baseSemantic.Components, candidateSemantic.Components)...)
	changes = append(changes, compareRules(baseSemantic.Rules, candidateSemantic.Rules)...)
	changes = append(changes, compareAllowEntries(baseSemantic.Rules, candidateSemantic.Rules)...)
	changes = append(changes, compareCapabilities(baseSemantic.Capabilities, candidateSemantic.Capabilities)...)
	changes = append(changes, compareExceptions(baseSemantic.Exceptions, candidateSemantic.Exceptions)...)

	sort.Slice(changes, func(i, j int) bool {
		return changeLess(changes[i], changes[j])
	})
	return changes
}

func compareComponents(base, candidate []policy.SemanticComponent) []Change {
	baseByName := make(map[string]policy.SemanticComponent, len(base))
	for _, component := range base {
		baseByName[component.Name] = component
	}
	candidateByName := make(map[string]policy.SemanticComponent, len(candidate))
	for _, component := range candidate {
		candidateByName[component.Name] = component
	}
	changes := make([]Change, 0)
	for name, before := range baseByName {
		after, exists := candidateByName[name]
		if !exists {
			changes = append(changes, Change{
				Action:   ActionRemoved,
				Entity:   EntityComponent,
				Identity: name,
				Before:   &Fragment{Component: componentFragment(before)},
			})
			continue
		}
		if !equalComponent(before, after) {
			changes = append(changes, Change{
				Action:   ActionChanged,
				Entity:   EntityComponent,
				Identity: name,
				Before:   &Fragment{Component: componentFragment(before)},
				After:    &Fragment{Component: componentFragment(after)},
			})
		}
	}
	for name, after := range candidateByName {
		if _, exists := baseByName[name]; !exists {
			changes = append(changes, Change{
				Action:   ActionAdded,
				Entity:   EntityComponent,
				Identity: name,
				After:    &Fragment{Component: componentFragment(after)},
			})
		}
	}
	return changes
}

func compareRules(base, candidate []policy.SemanticRule) []Change {
	baseByID := make(map[string]policy.SemanticRule, len(base))
	for _, rule := range base {
		baseByID[rule.ID] = rule
	}
	candidateByID := make(map[string]policy.SemanticRule, len(candidate))
	for _, rule := range candidate {
		candidateByID[rule.ID] = rule
	}
	changes := make([]Change, 0)
	for id, before := range baseByID {
		after, exists := candidateByID[id]
		if !exists {
			changes = append(changes, Change{
				Action:   ActionRemoved,
				Entity:   EntityRule,
				Identity: id,
				Before:   &Fragment{Rule: ruleFragment(before)},
			})
			continue
		}
		if before.From != after.From || before.Priority != after.Priority || before.Kind != after.Kind {
			changes = append(changes, Change{
				Action:   ActionChanged,
				Entity:   EntityRule,
				Identity: id,
				Before:   &Fragment{Rule: ruleFragment(before)},
				After:    &Fragment{Rule: ruleFragment(after)},
			})
		}
	}
	for id, after := range candidateByID {
		if _, exists := baseByID[id]; !exists {
			changes = append(changes, Change{
				Action:   ActionAdded,
				Entity:   EntityRule,
				Identity: id,
				After:    &Fragment{Rule: ruleFragment(after)},
			})
		}
	}
	return changes
}

func compareAllowEntries(base, candidate []policy.SemanticRule) []Change {
	baseEntries := allowEntries(base)
	candidateEntries := allowEntries(candidate)
	changes := make([]Change, 0)
	for identity, before := range baseEntries {
		after, exists := candidateEntries[identity]
		if !exists {
			changes = append(changes, Change{
				Action:   ActionRemoved,
				Entity:   EntityAllowEntry,
				Identity: identity,
				Before:   &Fragment{AllowEntry: before},
			})
			continue
		}
		if !equalAllowEntry(before, after) {
			changes = append(changes, Change{
				Action:   ActionChanged,
				Entity:   EntityAllowEntry,
				Identity: identity,
				Before:   &Fragment{AllowEntry: before},
				After:    &Fragment{AllowEntry: after},
			})
		}
	}
	for identity, after := range candidateEntries {
		if _, exists := baseEntries[identity]; !exists {
			changes = append(changes, Change{
				Action:   ActionAdded,
				Entity:   EntityAllowEntry,
				Identity: identity,
				After:    &Fragment{AllowEntry: after},
			})
		}
	}
	return changes
}

func allowEntries(rules []policy.SemanticRule) map[string]*AllowEntryFragment {
	entries := make(map[string]*AllowEntryFragment)
	for _, rule := range rules {
		for _, target := range rule.Allow.Components {
			fragment := &AllowEntryFragment{Target: &TargetFragment{
				Same:          target.Same,
				Component:     target.Component,
				AllFirstParty: target.AllFirstParty,
			}}
			entries[allowTargetIdentity(rule.ID, target)] = fragment
		}
		for _, capability := range rule.Allow.Capabilities {
			entries[rule.ID+"/capability/"+capability] = &AllowEntryFragment{Capability: capability}
		}
		for _, kind := range rule.Allow.Kinds {
			entries[rule.ID+"/kind/"+kind] = &AllowEntryFragment{Kind: kind}
		}
	}
	return entries
}

func equalAllowEntry(left, right *AllowEntryFragment) bool {
	if left.Capability != right.Capability || left.Kind != right.Kind {
		return false
	}
	if left.Target == nil || right.Target == nil {
		return left.Target == nil && right.Target == nil
	}
	return *left.Target == *right.Target
}

func allowTargetIdentity(ruleID string, target policy.SemanticTarget) string {
	switch {
	case target.AllFirstParty:
		return ruleID + "/all-first-party"
	case target.Same != "":
		return ruleID + "/same/" + target.Same
	default:
		return ruleID + "/component/" + target.Component
	}
}

func compareCapabilities(base, candidate []policy.SemanticCapability) []Change {
	baseByName := make(map[string]policy.SemanticCapability, len(base))
	for _, capability := range base {
		baseByName[capability.Name] = capability
	}
	candidateByName := make(map[string]policy.SemanticCapability, len(candidate))
	for _, capability := range candidate {
		candidateByName[capability.Name] = capability
	}
	changes := make([]Change, 0)
	for name, before := range baseByName {
		after, exists := candidateByName[name]
		if !exists {
			changes = append(changes, Change{
				Action:   ActionRemoved,
				Entity:   EntityCapability,
				Identity: name,
				Before:   &Fragment{Capability: capabilityFragment(before)},
			})
			continue
		}
		if !equalCapability(before, after) {
			changes = append(changes, Change{
				Action:   ActionChanged,
				Entity:   EntityCapability,
				Identity: name,
				Before:   &Fragment{Capability: capabilityFragment(before)},
				After:    &Fragment{Capability: capabilityFragment(after)},
			})
		}
	}
	for name, after := range candidateByName {
		if _, exists := baseByName[name]; !exists {
			changes = append(changes, Change{
				Action:   ActionAdded,
				Entity:   EntityCapability,
				Identity: name,
				After:    &Fragment{Capability: capabilityFragment(after)},
			})
		}
	}
	return changes
}

func compareExceptions(base, candidate []policy.SemanticException) []Change {
	baseByID := make(map[string]policy.SemanticException, len(base))
	for _, exception := range base {
		baseByID[exception.ID] = exception
	}
	candidateByID := make(map[string]policy.SemanticException, len(candidate))
	for _, exception := range candidate {
		candidateByID[exception.ID] = exception
	}
	changes := make([]Change, 0)
	for id, before := range baseByID {
		after, exists := candidateByID[id]
		if !exists {
			changes = append(changes, Change{
				Action:   ActionRemoved,
				Entity:   EntityException,
				Identity: id,
				Before:   &Fragment{Exception: exceptionFragment(before)},
			})
			continue
		}
		if !equalException(before, after) {
			changes = append(changes, Change{
				Action:   ActionChanged,
				Entity:   EntityException,
				Identity: id,
				Before:   &Fragment{Exception: exceptionFragment(before)},
				After:    &Fragment{Exception: exceptionFragment(after)},
			})
		}
	}
	for id, after := range candidateByID {
		if _, exists := baseByID[id]; !exists {
			changes = append(changes, Change{
				Action:   ActionAdded,
				Entity:   EntityException,
				Identity: id,
				After:    &Fragment{Exception: exceptionFragment(after)},
			})
		}
	}
	return changes
}

func componentFragment(component policy.SemanticComponent) *ComponentFragment {
	fragment := &ComponentFragment{
		Name:  component.Name,
		Paths: append([]string(nil), component.Paths...),
	}
	if component.Imports != nil {
		fragment.Imports = &ImportFragment{Exact: component.Imports.Exact}
	}
	return fragment
}

func ruleFragment(rule policy.SemanticRule) *RuleFragment {
	return &RuleFragment{
		From:     rule.From,
		Priority: rule.Priority,
		Kind:     rule.Kind,
	}
}

func capabilityFragment(capability policy.SemanticCapability) *CapabilityFragment {
	return &CapabilityFragment{
		Name:          capability.Name,
		Target:        capability.Target,
		Package:       capability.Package,
		Functions:     append([]string(nil), capability.Functions...),
		ReasonHash:    textHash(capability.Reason),
		OwnerHash:     textHash(capability.Owner),
		ReferenceHash: textHash(capability.Reference),
	}
}

func exceptionFragment(exception policy.SemanticException) *ExceptionFragment {
	return &ExceptionFragment{
		ID:            exception.ID,
		Source:        exception.Source,
		Dependency:    exception.Dependency,
		ReasonHash:    textHash(exception.Reason),
		OwnerHash:     textHash(exception.Owner),
		ReferenceHash: textHash(exception.Reference),
		ExpiresOn:     exception.ExpiresOn,
	}
}

func contextsFragment(contexts policy.SemanticContexts) *ContextsFragment {
	values := append([]string(nil), contexts.Values...)
	if values == nil {
		values = []string{}
	}
	return &ContextsFragment{Mode: contexts.Mode, Values: values}
}

func equalComponent(left, right policy.SemanticComponent) bool {
	if left.Name != right.Name || !equalStrings(left.Paths, right.Paths) {
		return false
	}
	if left.Imports == nil || right.Imports == nil {
		return left.Imports == nil && right.Imports == nil
	}
	return left.Imports.Exact == right.Imports.Exact
}

func equalCapability(left, right policy.SemanticCapability) bool {
	return left.Name == right.Name &&
		left.Target == right.Target &&
		left.Package == right.Package &&
		equalStrings(left.Functions, right.Functions) &&
		left.Reason == right.Reason &&
		left.Owner == right.Owner &&
		left.Reference == right.Reference
}

func equalException(left, right policy.SemanticException) bool {
	return left.ID == right.ID &&
		left.Source == right.Source &&
		left.Dependency == right.Dependency &&
		left.Reason == right.Reason &&
		left.Owner == right.Owner &&
		left.Reference == right.Reference &&
		left.ExpiresOn == right.ExpiresOn
}

func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func textHash(value string) string {
	digest := sha256.Sum256([]byte(value))
	return hex.EncodeToString(digest[:])
}
