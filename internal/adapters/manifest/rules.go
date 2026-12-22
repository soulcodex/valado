package manifest

import (
	"fmt"
	"strconv"

	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func compileRules(
	source *sourceDocument,
	definitions []ruleDocument,
	components map[string]domainpolicy.Component,
	capabilities map[string]domainpolicy.Capability,
) ([]domainpolicy.Rule, *Failure) {
	rules := make([]domainpolicy.Rule, 0, len(definitions))
	ruleIDs := make(map[string]struct{}, len(definitions))

	for index, definition := range definitions {
		path := []string{"rules", strconv.Itoa(index)}
		id, err := domainpolicy.NewRuleID(definition.ID)
		if err != nil {
			return nil, source.failure(append(path, "id"), "invalid-policy", err.Error(), err)
		}
		if _, duplicate := ruleIDs[id.String()]; duplicate {
			return nil, source.failure(append(path, "id"), "invalid-policy",
				fmt.Sprintf("duplicate rule %q", id), nil)
		}
		ruleIDs[id.String()] = struct{}{}
		from, err := domainpolicy.NewComponentName(definition.From)
		if err != nil {
			return nil, source.failure(append(path, "from"), "invalid-policy", err.Error(), err)
		}
		kind := domainpolicy.RuleKindStandard
		if definition.Kind != "" {
			kind, err = domainpolicy.ParseRuleKind(definition.Kind)
			if err != nil {
				return nil, source.failure(append(path, "kind"), "invalid-policy", err.Error(), err)
			}
		}

		targets := make([]domainpolicy.TargetRef, 0, len(definition.Allow.Components))
		for targetIndex, targetDefinition := range definition.Allow.Components {
			targetPath := append(append([]string(nil), path...), "allow", "components", strconv.Itoa(targetIndex))
			target, failure := compileTargetRef(source, targetDefinition, targetPath)
			if failure != nil {
				return nil, failure
			}
			if target.IsAllFirstParty() && kind != domainpolicy.RuleKindComposition && kind != domainpolicy.RuleKindTechnical {
				return nil, source.failure(targetPath, "wildcard-rule-kind",
					`"*" is allowed only in a composition or technical rule`, nil)
			}
			targets = append(targets, target)
		}
		capabilityNames := make([]domainpolicy.CapabilityName, 0, len(definition.Allow.Capabilities))
		for capabilityIndex, value := range definition.Allow.Capabilities {
			name, err := domainpolicy.NewCapabilityName(value)
			if err != nil {
				return nil, source.failure(
					append(append([]string(nil), path...), "allow", "capabilities", strconv.Itoa(capabilityIndex)),
					"invalid-policy", err.Error(), err)
			}
			capabilityNames = append(capabilityNames, name)
		}
		kinds := make([]domainpolicy.AllowedKind, 0, len(definition.Allow.Kinds))
		for kindIndex, value := range definition.Allow.Kinds {
			allowedKind, err := domainpolicy.ParseAllowedKind(value)
			if err != nil {
				return nil, source.failure(
					append(append([]string(nil), path...), "allow", "kinds", strconv.Itoa(kindIndex)),
					"invalid-policy", err.Error(), err)
			}
			kinds = append(kinds, allowedKind)
		}
		allow, err := domainpolicy.NewAllow(targets, capabilityNames, kinds)
		if err != nil {
			return nil, source.failure(append(path, "allow"), "invalid-policy", err.Error(), err)
		}
		rule, err := domainpolicy.NewRule(id, from, kind, allow)
		if err != nil {
			return nil, source.failure(path, "invalid-policy", err.Error(), err)
		}
		if failure := checkCapabilityShadowing(source, path, rule, allow, components, capabilities); failure != nil {
			return nil, failure
		}
		rules = append(rules, rule)
	}

	if failure := checkDuplicateSourceRules(source, rules); failure != nil {
		return nil, failure
	}
	return rules, nil
}

func compileTargetRef(source *sourceDocument, definition targetDocument, path []string) (domainpolicy.TargetRef, *Failure) {
	switch {
	case definition.wildcard:
		return domainpolicy.NewAllFirstPartyTargetRef(), nil
	case definition.same != "":
		name, err := domainpolicy.NewComponentName(definition.same)
		if err != nil {
			return domainpolicy.TargetRef{}, source.failure(path, "invalid-policy", err.Error(), err)
		}
		return domainpolicy.NewSameTargetRef(name), nil
	default:
		name, err := domainpolicy.NewComponentName(definition.component)
		if err != nil {
			return domainpolicy.TargetRef{}, source.failure(path, "invalid-policy", err.Error(), err)
		}
		return domainpolicy.NewComponentTargetRef(name), nil
	}
}

func checkCapabilityShadowing(
	source *sourceDocument,
	path []string,
	rule domainpolicy.Rule,
	allow domainpolicy.Allow,
	components map[string]domainpolicy.Component,
	capabilities map[string]domainpolicy.Capability,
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

func broadlyAllows(allow domainpolicy.Allow, from, target domainpolicy.ComponentName, components map[string]domainpolicy.Component) bool {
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

func checkDuplicateSourceRules(source *sourceDocument, rules []domainpolicy.Rule) *Failure {
	sources := make(map[string]struct{}, len(rules))
	for index, rule := range rules {
		from := rule.From().String()
		if _, duplicate := sources[from]; duplicate {
			return source.failure([]string{"rules", strconv.Itoa(index), "from"},
				"ambiguous-source-rule", fmt.Sprintf("component %q has more than one rule", from), nil)
		}
		sources[from] = struct{}{}
	}
	return nil
}
