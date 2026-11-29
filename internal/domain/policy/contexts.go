package policy

import (
	"fmt"
	"sort"
)

type Contexts struct {
	declared bool
	values   []ContextName
}

func InferContexts() Contexts {
	return Contexts{}
}

func DeclareContexts(values []ContextName) (Contexts, error) {
	if len(values) == 0 {
		return Contexts{}, fmt.Errorf("declared contexts must not be empty")
	}
	valueCopy := append([]ContextName(nil), values...)
	seen := make(map[string]struct{}, len(valueCopy))
	for _, value := range valueCopy {
		if value.IsZero() {
			return Contexts{}, fmt.Errorf("declared context must not be zero")
		}
		if _, duplicate := seen[value.String()]; duplicate {
			return Contexts{}, fmt.Errorf("duplicate declared context %q", value)
		}
		seen[value.String()] = struct{}{}
	}
	sort.Slice(valueCopy, func(i, j int) bool {
		return valueCopy[i].String() < valueCopy[j].String()
	})
	return Contexts{declared: true, values: valueCopy}, nil
}

func (c Contexts) IsDeclared() bool { return c.declared }

func (c Contexts) Values() []ContextName {
	return append([]ContextName(nil), c.values...)
}

// Declares reports exact, case-sensitive membership of an observed value in the
// authoritative declaration list.
func (c Contexts) Declares(value ContextValue) bool {
	for _, declared := range c.values {
		if declared.String() == value.String() {
			return true
		}
	}
	return false
}

func (c Contexts) IsZero() bool { return !c.declared && len(c.values) == 0 }

type Limits struct {
	maxFindings int
}

func NewLimits(maxFindings int) (Limits, error) {
	if maxFindings <= 0 {
		return Limits{}, fmt.Errorf("max findings must be positive")
	}
	return Limits{maxFindings: maxFindings}, nil
}

func (l Limits) MaxFindings() int { return l.maxFindings }

func (l Limits) IsZero() bool { return l.maxFindings == 0 }
