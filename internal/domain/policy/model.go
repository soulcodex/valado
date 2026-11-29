package policy

import (
	"fmt"
	"sort"
)

type PolicyPlanInput struct {
	Components   []Component
	Rules        []Rule
	Capabilities []Capability
	Exceptions   []Exception
	Contexts     Contexts
	Limits       Limits
}

type PolicyPlan struct {
	components   []Component
	rules        []Rule
	capabilities []Capability
	exceptions   []Exception
	contexts     Contexts
	limits       Limits
	hash         PolicyHash
}

func NewPolicyPlan(input PolicyPlanInput) (PolicyPlan, error) {
	plan := PolicyPlan{
		components:   append([]Component(nil), input.Components...),
		rules:        append([]Rule(nil), input.Rules...),
		capabilities: append([]Capability(nil), input.Capabilities...),
		exceptions:   append([]Exception(nil), input.Exceptions...),
		contexts:     input.Contexts,
		limits:       input.Limits,
	}
	if err := plan.validateAndCanonicalize(); err != nil {
		return PolicyPlan{}, err
	}
	hash, err := hashPolicy(plan)
	if err != nil {
		return PolicyPlan{}, fmt.Errorf("hash policy: %w", err)
	}
	plan.hash = hash
	return plan, nil
}

func (p PolicyPlan) Components() []Component {
	return append([]Component(nil), p.components...)
}

func (p PolicyPlan) Rules() []Rule {
	return append([]Rule(nil), p.rules...)
}

func (p PolicyPlan) Capabilities() []Capability {
	return append([]Capability(nil), p.capabilities...)
}

func (p PolicyPlan) Exceptions() []Exception {
	return append([]Exception(nil), p.exceptions...)
}

func (p PolicyPlan) Contexts() Contexts { return p.contexts }

func (p PolicyPlan) Limits() Limits { return p.limits }

func (p PolicyPlan) Hash() PolicyHash { return p.hash }

// FirstPartyComponents returns the declared path components that an
// all-first-party target expands to. Exact external-import components are
// target classifiers and are never first-party targets.
func (p PolicyPlan) FirstPartyComponents() []ComponentName {
	names := make([]ComponentName, 0, len(p.components))
	for _, component := range p.components {
		if !component.IsExactImport() {
			names = append(names, component.Name())
		}
	}
	return names
}

func (p *PolicyPlan) validateAndCanonicalize() error {
	if p.limits.IsZero() {
		return fmt.Errorf("policy limits must be set")
	}

	components := make(map[string]Component, len(p.components))
	exactImports := make(map[string]struct{}, len(p.components))
	for _, component := range p.components {
		if component.IsZero() {
			return fmt.Errorf("policy contains a zero component")
		}
		name := component.Name().String()
		if _, duplicate := components[name]; duplicate {
			return fmt.Errorf("duplicate component %q", name)
		}
		components[name] = component
		if exactImport, ok := component.ExactImport(); ok {
			if _, duplicate := exactImports[exactImport.String()]; duplicate {
				return fmt.Errorf("duplicate exact import %q", exactImport)
			}
			exactImports[exactImport.String()] = struct{}{}
		}
	}
	sort.Slice(p.components, func(i, j int) bool {
		return p.components[i].Name().String() < p.components[j].Name().String()
	})

	capabilities := make(map[string]Capability, len(p.capabilities))
	for _, capability := range p.capabilities {
		if capability.IsZero() {
			return fmt.Errorf("policy contains a zero capability")
		}
		if _, duplicate := capabilities[capability.Name().String()]; duplicate {
			return fmt.Errorf("duplicate capability %q", capability.Name())
		}
		if _, exists := components[capability.Target().String()]; !exists {
			return fmt.Errorf("capability %q targets unknown component %q", capability.Name(), capability.Target())
		}
		capabilities[capability.Name().String()] = capability
	}
	sort.Slice(p.capabilities, func(i, j int) bool {
		return p.capabilities[i].Name().String() < p.capabilities[j].Name().String()
	})

	rules := make(map[string]Rule, len(p.rules))
	topPriority := make(map[string]int, len(p.rules))
	topPriorityCount := make(map[string]int, len(p.rules))
	for _, rule := range p.rules {
		if rule.IsZero() {
			return fmt.Errorf("policy contains a zero rule")
		}
		if _, duplicate := rules[rule.ID().String()]; duplicate {
			return fmt.Errorf("duplicate rule %q", rule.ID())
		}
		rules[rule.ID().String()] = rule

		source, exists := components[rule.From().String()]
		if !exists {
			return fmt.Errorf("rule %q references unknown source component %q", rule.ID(), rule.From())
		}
		if source.IsExactImport() {
			return fmt.Errorf("rule %q source %q must be a path component", rule.ID(), rule.From())
		}
		for _, ref := range rule.Allow().Components() {
			if ref.IsAllFirstParty() {
				if !rule.Kind().allowsWildcardTarget() {
					return fmt.Errorf("rule %q wildcard target requires a composition or technical rule", rule.ID())
				}
				continue
			}
			resolved := ref.Component()
			if ref.IsSame() {
				if resolved != rule.From() {
					return fmt.Errorf("rule %q same target must name its source component", rule.ID())
				}
			} else if _, exists := components[resolved.String()]; !exists {
				return fmt.Errorf("rule %q allows unknown component %q", rule.ID(), resolved)
			}
		}
		for _, name := range rule.Allow().Capabilities() {
			capability, exists := capabilities[name.String()]
			if !exists {
				return fmt.Errorf("rule %q references unknown capability %q", rule.ID(), name)
			}
			for _, ref := range rule.Allow().Components() {
				if ref.IsAllFirstParty() {
					target, exists := components[capability.Target().String()]
					if exists && !target.IsExactImport() {
						return fmt.Errorf("rule %q broadly allows capability %q target %q", rule.ID(), name, capability.Target())
					}
					continue
				}
				resolved := ref.Component()
				if ref.IsSame() {
					resolved = rule.From()
				}
				if resolved == capability.Target() {
					return fmt.Errorf("rule %q broadly allows capability %q target %q", rule.ID(), name, capability.Target())
				}
			}
		}

		currentTop, seenTop := topPriority[rule.From().String()]
		if !seenTop || rule.Priority() > currentTop {
			topPriority[rule.From().String()] = rule.Priority()
			topPriorityCount[rule.From().String()] = 1
		} else if rule.Priority() == currentTop {
			topPriorityCount[rule.From().String()]++
		}
	}
	for component, count := range topPriorityCount {
		if count > 1 {
			return fmt.Errorf("component %q has a top-priority rule tie", component)
		}
	}
	sort.Slice(p.rules, func(i, j int) bool {
		return p.rules[i].ID().String() < p.rules[j].ID().String()
	})

	exceptions := make(map[string]Exception, len(p.exceptions))
	for _, exception := range p.exceptions {
		if exception.IsZero() {
			return fmt.Errorf("policy contains a zero exception")
		}
		if _, duplicate := exceptions[exception.ID().String()]; duplicate {
			return fmt.Errorf("duplicate exception %q", exception.ID())
		}
		exceptions[exception.ID().String()] = exception
		source, exists := components[exception.Source().String()]
		if !exists {
			return fmt.Errorf("exception %q references unknown source component %q", exception.ID(), exception.Source())
		}
		if source.IsExactImport() {
			return fmt.Errorf("exception %q source %q must be a path component", exception.ID(), exception.Source())
		}
	}
	sort.Slice(p.exceptions, func(i, j int) bool {
		return p.exceptions[i].ID().String() < p.exceptions[j].ID().String()
	})

	if p.contexts.IsDeclared() {
		hasContext := false
		for _, component := range p.components {
			if !component.IsExactImport() && component.hasContextCapture() {
				hasContext = true
				break
			}
		}
		if !hasContext {
			return fmt.Errorf("declared contexts require a path selector with a context capture")
		}
	}

	return nil
}
