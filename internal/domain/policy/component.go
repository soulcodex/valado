package policy

import (
	"fmt"
	"sort"
)

type Component struct {
	name        ComponentName
	selectors   []Selector
	exactImport DependencyRef
	isExact     bool
}

func NewPathComponent(name ComponentName, selectors []Selector) (Component, error) {
	if name.IsZero() {
		return Component{}, fmt.Errorf("path component name must not be zero")
	}
	if len(selectors) == 0 {
		return Component{}, fmt.Errorf("path component %q must have at least one selector", name)
	}
	selectorCopy := append([]Selector(nil), selectors...)
	seen := make(map[string]struct{}, len(selectorCopy))
	for _, selector := range selectorCopy {
		if selector.IsZero() {
			return Component{}, fmt.Errorf("path component %q contains a zero selector", name)
		}
		if _, duplicate := seen[selector.String()]; duplicate {
			return Component{}, fmt.Errorf("path component %q contains duplicate selector %q", name, selector)
		}
		seen[selector.String()] = struct{}{}
	}
	sort.Slice(selectorCopy, func(i, j int) bool {
		return selectorCopy[i].String() < selectorCopy[j].String()
	})
	return Component{name: name, selectors: selectorCopy}, nil
}

func NewExactImportComponent(name ComponentName, exactImport DependencyRef) (Component, error) {
	if name.IsZero() {
		return Component{}, fmt.Errorf("import component name must not be zero")
	}
	if exactImport.IsZero() {
		return Component{}, fmt.Errorf("import component %q must have an exact import", name)
	}
	return Component{name: name, exactImport: exactImport, isExact: true}, nil
}

func (c Component) Name() ComponentName { return c.name }

func (c Component) Selectors() []Selector {
	return append([]Selector(nil), c.selectors...)
}

func (c Component) ExactImport() (DependencyRef, bool) {
	return c.exactImport, c.isExact
}

func (c Component) IsExactImport() bool { return c.isExact }

func (c Component) IsZero() bool { return c.name.IsZero() }

func (c Component) hasContextCapture() bool {
	for _, selector := range c.selectors {
		for _, capture := range selector.Captures() {
			if capture.String() == "context" {
				return true
			}
		}
	}
	return false
}

type RuleKind string

const (
	RuleKindStandard    RuleKind = "standard"
	RuleKindComposition RuleKind = "composition"
	RuleKindTechnical   RuleKind = "technical"
)

func ParseRuleKind(value string) (RuleKind, error) {
	kind := RuleKind(value)
	switch kind {
	case RuleKindStandard, RuleKindComposition, RuleKindTechnical:
		return kind, nil
	default:
		return "", fmt.Errorf("unsupported rule kind %q", value)
	}
}

func (k RuleKind) String() string { return string(k) }

func (k RuleKind) allowsWildcardTarget() bool {
	return k == RuleKindComposition || k == RuleKindTechnical
}

type Rule struct {
	id       RuleID
	from     ComponentName
	priority int
	kind     RuleKind
	allow    Allow
}

func NewRule(id RuleID, from ComponentName, priority int, kind RuleKind, allow Allow) (Rule, error) {
	if id.IsZero() {
		return Rule{}, fmt.Errorf("rule id must not be zero")
	}
	if from.IsZero() {
		return Rule{}, fmt.Errorf("rule %q source must not be zero", id)
	}
	if priority < 0 {
		return Rule{}, fmt.Errorf("rule %q priority must not be negative", id)
	}
	if _, err := ParseRuleKind(kind.String()); err != nil {
		return Rule{}, fmt.Errorf("rule %q: %w", id, err)
	}
	return Rule{id: id, from: from, priority: priority, kind: kind, allow: allow}, nil
}

func (r Rule) ID() RuleID { return r.id }

func (r Rule) From() ComponentName { return r.from }

func (r Rule) Priority() int { return r.priority }

func (r Rule) Kind() RuleKind { return r.kind }

func (r Rule) Allow() Allow { return r.allow }

func (r Rule) IsZero() bool { return r.id.IsZero() }
