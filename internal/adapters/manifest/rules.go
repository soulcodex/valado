package manifest

import (
	"fmt"
	"strconv"

	"github.com/soulcodex/valado/internal/domain/policy"
)

func compileRules(
	source *sourceDocument,
	definitions []ruleDocument,
	components map[string]policy.Component,
	capabilities map[string]policy.Capability,
) ([]policy.Rule, *Failure) {
	rules := make([]policy.Rule, 0, len(definitions))
	ruleIDs := make(map[string]struct{}, len(definitions))

	for index, definition := range definitions {
		path := []string{"rules", strconv.Itoa(index)}
		id, err := policy.NewRuleID(definition.ID)
		if err != nil {
			return nil, source.failure(append(path, "id"), "invalid-policy", err.Error(), err)
		}
		if _, duplicate := ruleIDs[id.String()]; duplicate {
			return nil, source.failure(append(path, "id"), "invalid-policy",
				fmt.Sprintf("duplicate rule %q", id), nil)
		}
		ruleIDs[id.String()] = struct{}{}
		from, err := policy.NewComponentName(definition.From)
		if err != nil {
			return nil, source.failure(append(path, "from"), "invalid-policy", err.Error(), err)
		}
		kind := policy.RuleKindStandard
		if definition.Kind != "" {
			kind, err = policy.ParseRuleKind(definition.Kind)
			if err != nil {
				return nil, source.failure(append(path, "kind"), "invalid-policy", err.Error(), err)
			}
		}

		targets := make([]policy.TargetRef, 0, len(definition.Allow.Components))
		for targetIndex, targetDefinition := range definition.Allow.Components {
			targetPath := append(append([]string(nil), path...), "allow", "components", strconv.Itoa(targetIndex))
			target, failure := compileTargetRef(source, targetDefinition, targetPath)
			if failure != nil {
				return nil, failure
			}
			if target.IsAllFirstParty() && kind != policy.RuleKindComposition && kind != policy.RuleKindTechnical {
				return nil, source.failure(targetPath, "wildcard-rule-kind",
					`"*" is allowed only in a composition or technical rule`, nil)
			}
			targets = append(targets, target)
		}
		capabilityNames := make([]policy.CapabilityName, 0, len(definition.Allow.Capabilities))
		for capabilityIndex, value := range definition.Allow.Capabilities {
			name, err := policy.NewCapabilityName(value)
			if err != nil {
				return nil, source.failure(
					append(append([]string(nil), path...), "allow", "capabilities", strconv.Itoa(capabilityIndex)),
					"invalid-policy", err.Error(), err)
			}
			capabilityNames = append(capabilityNames, name)
		}
		kinds := make([]policy.AllowedKind, 0, len(definition.Allow.Kinds))
		for kindIndex, value := range definition.Allow.Kinds {
			allowedKind, err := policy.ParseAllowedKind(value)
			if err != nil {
				return nil, source.failure(
					append(append([]string(nil), path...), "allow", "kinds", strconv.Itoa(kindIndex)),
					"invalid-policy", err.Error(), err)
			}
			kinds = append(kinds, allowedKind)
		}
		allow, err := policy.NewAllow(targets, capabilityNames, kinds)
		if err != nil {
			return nil, source.failure(append(path, "allow"), "invalid-policy", err.Error(), err)
		}
		rule, err := policy.NewRule(id, from, definition.Priority, kind, allow)
		if err != nil {
			return nil, source.failure(path, "invalid-policy", err.Error(), err)
		}
		if failure := checkCapabilityShadowing(source, path, rule, allow, components, capabilities); failure != nil {
			return nil, failure
		}
		rules = append(rules, rule)
	}

	if failure := checkPriorityTies(source, rules); failure != nil {
		return nil, failure
	}
	return rules, nil
}

func compileTargetRef(source *sourceDocument, definition targetDocument, path []string) (policy.TargetRef, *Failure) {
	switch {
	case definition.wildcard:
		return policy.NewAllFirstPartyTargetRef(), nil
	case definition.same != "":
		name, err := policy.NewComponentName(definition.same)
		if err != nil {
			return policy.TargetRef{}, source.failure(path, "invalid-policy", err.Error(), err)
		}
		return policy.NewSameTargetRef(name), nil
	default:
		name, err := policy.NewComponentName(definition.component)
		if err != nil {
			return policy.TargetRef{}, source.failure(path, "invalid-policy", err.Error(), err)
		}
		return policy.NewComponentTargetRef(name), nil
	}
}

func checkCapabilityShadowing(
	source *sourceDocument,
	path []string,
	rule policy.Rule,
	allow policy.Allow,
	components map[string]policy.Component,
	capabilities map[string]policy.Capability,
) *Failure {
	for _, name := range allow.Capabilities() {
		capability, exists := capabilities[name.String()]
		if !exists {
			return source.failure(append(path, "allow", "capabilities"), "invalid-policy",
				fmt.Sprintf("rule %q references unknown capability %q", rule.ID(), name), nil)
		}
		if broadlyAllows(allow, rule.From(), capability.Target(), components) {
			return source.failure(append(path, "allow"), "capability-shadowed",
				fmt.Sprintf("rule %q broadly allows capability %q target %q",
					rule.ID(), name, capability.Target()), nil)
		}
	}
	return nil
}

func broadlyAllows(allow policy.Allow, from, target policy.ComponentName, components map[string]policy.Component) bool {
	for _, ref := range allow.Components() {
		if ref.IsAllFirstParty() {
			component, exists := components[target.String()]
			if exists && !component.IsExactImport() {
				return true
			}
			continue
		}
		resolved := ref.Component()
		if ref.IsSame() {
			resolved = from
		}
		if resolved == target {
			return true
		}
	}
	return false
}

func checkPriorityTies(source *sourceDocument, rules []policy.Rule) *Failure {
	topPriority := make(map[string]int, len(rules))
	for _, rule := range rules {
		from := rule.From().String()
		if priority, exists := topPriority[from]; !exists || rule.Priority() > priority {
			topPriority[from] = rule.Priority()
		}
	}
	seenTop := make(map[string]struct{}, len(rules))
	for index, rule := range rules {
		from := rule.From().String()
		if rule.Priority() != topPriority[from] {
			continue
		}
		if _, seen := seenTop[from]; seen {
			return source.failure([]string{"rules", strconv.Itoa(index), "priority"},
				"priority-tie", fmt.Sprintf("component %q has a top-priority rule tie", from), nil)
		}
		seenTop[from] = struct{}{}
	}
	return nil
}
