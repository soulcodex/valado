package analysis

import (
	"github.com/soulcodex/valado/internal/domain/policy"
)

type SubjectInput struct {
	SourceUnit      *policy.LogicalPath
	SourceComponent *policy.ComponentName
	Dependency      *Dependency
	Rule            *policy.RuleID
	Capability      *policy.CapabilityName
	Context         *policy.ContextValue
}

type Subject struct {
	sourceUnit      *policy.LogicalPath
	sourceComponent *policy.ComponentName
	dependency      *Dependency
	rule            *policy.RuleID
	capability      *policy.CapabilityName
	context         *policy.ContextValue
}

func NewSubject(input SubjectInput) Subject {
	subject := Subject{}
	if input.SourceUnit != nil && !input.SourceUnit.IsZero() {
		value := *input.SourceUnit
		subject.sourceUnit = &value
	}
	if input.SourceComponent != nil && !input.SourceComponent.IsZero() {
		value := *input.SourceComponent
		subject.sourceComponent = &value
	}
	if input.Dependency != nil && !input.Dependency.IsZero() {
		value := *input.Dependency
		subject.dependency = &value
	}
	if input.Rule != nil && !input.Rule.IsZero() {
		value := *input.Rule
		subject.rule = &value
	}
	if input.Capability != nil && !input.Capability.IsZero() {
		value := *input.Capability
		subject.capability = &value
	}
	if input.Context != nil && !input.Context.IsZero() {
		value := *input.Context
		subject.context = &value
	}
	return subject
}

func (s Subject) SourceUnit() (policy.LogicalPath, bool) {
	if s.sourceUnit == nil {
		return policy.LogicalPath{}, false
	}
	return *s.sourceUnit, true
}

func (s Subject) SourceComponent() (policy.ComponentName, bool) {
	if s.sourceComponent == nil {
		return policy.ComponentName{}, false
	}
	return *s.sourceComponent, true
}

func (s Subject) Dependency() (Dependency, bool) {
	if s.dependency == nil {
		return Dependency{}, false
	}
	return *s.dependency, true
}

func (s Subject) Rule() (policy.RuleID, bool) {
	if s.rule == nil {
		return policy.RuleID{}, false
	}
	return *s.rule, true
}

func (s Subject) Capability() (policy.CapabilityName, bool) {
	if s.capability == nil {
		return policy.CapabilityName{}, false
	}
	return *s.capability, true
}

func (s Subject) Context() (policy.ContextValue, bool) {
	if s.context == nil {
		return policy.ContextValue{}, false
	}
	return *s.context, true
}
