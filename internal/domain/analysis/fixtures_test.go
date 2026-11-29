package analysis_test

import (
	"testing"

	"github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

func mustLogicalPath(t *testing.T, value string) policy.LogicalPath {
	t.Helper()
	path, err := policy.NewLogicalPath(value)
	if err != nil {
		t.Fatalf("NewLogicalPath(%q): %v", value, err)
	}
	return path
}

func zeroLogicalPath() policy.LogicalPath { return policy.LogicalPath{} }

func mustComponentName(t *testing.T, value string) policy.ComponentName {
	t.Helper()
	name, err := policy.NewComponentName(value)
	if err != nil {
		t.Fatalf("NewComponentName(%q): %v", value, err)
	}
	return name
}

func mustRuleID(t *testing.T, value string) policy.RuleID {
	t.Helper()
	id, err := policy.NewRuleID(value)
	if err != nil {
		t.Fatalf("NewRuleID(%q): %v", value, err)
	}
	return id
}

func mustCapabilityName(t *testing.T, value string) policy.CapabilityName {
	t.Helper()
	name, err := policy.NewCapabilityName(value)
	if err != nil {
		t.Fatalf("NewCapabilityName(%q): %v", value, err)
	}
	return name
}

func mustContextValue(t *testing.T, value string) policy.ContextValue {
	t.Helper()
	context, err := policy.NewContextValue(value)
	if err != nil {
		t.Fatalf("NewContextValue(%q): %v", value, err)
	}
	return context
}

func mustPolicyHash(t *testing.T, maxFindings int) policy.PolicyHash {
	t.Helper()
	selector, err := policy.ParseSelector("internal/**")
	if err != nil {
		t.Fatalf("ParseSelector: %v", err)
	}
	component, err := policy.NewPathComponent(mustComponentName(t, "application"), []policy.Selector{selector})
	if err != nil {
		t.Fatalf("NewPathComponent: %v", err)
	}
	limits, err := policy.NewLimits(maxFindings)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	plan, err := policy.NewPolicyPlan(policy.PolicyPlanInput{
		Components: []policy.Component{component},
		Limits:     limits,
	})
	if err != nil {
		t.Fatalf("NewPolicyPlan: %v", err)
	}
	return plan.Hash()
}

func mustAdapter(t *testing.T, id, version string) analysis.AdapterIdentity {
	t.Helper()
	identity, err := analysis.NewAdapterIdentity(id, version)
	if err != nil {
		t.Fatalf("NewAdapterIdentity: %v", err)
	}
	return identity
}

func mustCode(t *testing.T, value string) analysis.Code {
	t.Helper()
	code, err := analysis.NewCode(value)
	if err != nil {
		t.Fatalf("NewCode(%q): %v", value, err)
	}
	return code
}

func mustDependency(t *testing.T, id string, kind analysis.DependencyKind) analysis.Dependency {
	t.Helper()
	dependencyID, err := analysis.NewDependencyID(id)
	if err != nil {
		t.Fatalf("NewDependencyID(%q): %v", id, err)
	}
	dependency, err := analysis.NewDependency(dependencyID, kind)
	if err != nil {
		t.Fatalf("NewDependency: %v", err)
	}
	return dependency
}

func mustLocation(t *testing.T, path string, line int) analysis.Location {
	t.Helper()
	location, err := analysis.NewLocation(mustLogicalPath(t, path), line)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	return location
}

func mustMessage(t *testing.T, value string) analysis.Message {
	t.Helper()
	message, err := analysis.NewMessage(value)
	if err != nil {
		t.Fatalf("NewMessage(%q): %v", value, err)
	}
	return message
}

func mustSubject(t *testing.T) analysis.Subject {
	t.Helper()
	sourceUnit := mustLogicalPath(t, "internal/app")
	sourceComponent := mustComponentName(t, "application")
	dependency := mustDependency(t, "example.com/legacy", analysis.DependencyProject)
	rule := mustRuleID(t, "application-depends-inward")
	capability := mustCapabilityName(t, "shared-utilities")
	context := mustContextValue(t, "accounts")
	return analysis.NewSubject(analysis.SubjectInput{
		SourceUnit:      &sourceUnit,
		SourceComponent: &sourceComponent,
		Dependency:      &dependency,
		Rule:            &rule,
		Capability:      &capability,
		Context:         &context,
	})
}

func baseFindingInput(t *testing.T) analysis.FindingInput {
	t.Helper()
	location := mustLocation(t, "internal/app/service.go", 12)
	message := mustMessage(t, "dependency is not allowed")
	return analysis.FindingInput{
		Adapter:    mustAdapter(t, "go", "v1"),
		PolicyHash: mustPolicyHash(t, 100),
		State:      analysis.StateViolation,
		Code:       mustCode(t, "dependency-not-allowed"),
		Subject:    mustSubject(t),
		Location:   &location,
		Message:    &message,
	}
}

func mustFinding(t *testing.T, input analysis.FindingInput) analysis.Finding {
	t.Helper()
	finding, err := analysis.NewFinding(input)
	if err != nil {
		t.Fatalf("NewFinding: %v", err)
	}
	return finding
}
