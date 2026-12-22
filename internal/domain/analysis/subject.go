package analysis

import (
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

type SubjectInput struct {
	SourceUnit      *domainpolicy.LogicalPath
	SourceComponent *domainpolicy.ComponentName
	Dependency      *Dependency
	Rule            *domainpolicy.RuleID
	Capability      *domainpolicy.CapabilityName
	Context         *domainpolicy.ContextValue
}

type Subject struct {
	sourceUnit      *domainpolicy.LogicalPath
	sourceComponent *domainpolicy.ComponentName
	dependency      *Dependency
	rule            *domainpolicy.RuleID
	capability      *domainpolicy.CapabilityName
	context         *domainpolicy.ContextValue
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

func (s Subject) SourceUnit() (domainpolicy.LogicalPath, bool) {
	if s.sourceUnit == nil {
		return domainpolicy.LogicalPath{}, false
	}
	return *s.sourceUnit, true
}

func (s Subject) SourceComponent() (domainpolicy.ComponentName, bool) {
	if s.sourceComponent == nil {
		return domainpolicy.ComponentName{}, false
	}
	return *s.sourceComponent, true
}

func (s Subject) Dependency() (Dependency, bool) {
	if s.dependency == nil {
		return Dependency{}, false
	}
	return *s.dependency, true
}

func (s Subject) Rule() (domainpolicy.RuleID, bool) {
	if s.rule == nil {
		return domainpolicy.RuleID{}, false
	}
	return *s.rule, true
}

func (s Subject) Capability() (domainpolicy.CapabilityName, bool) {
	if s.capability == nil {
		return domainpolicy.CapabilityName{}, false
	}
	return *s.capability, true
}

func (s Subject) Context() (domainpolicy.ContextValue, bool) {
	if s.context == nil {
		return domainpolicy.ContextValue{}, false
	}
	return *s.context, true
}
