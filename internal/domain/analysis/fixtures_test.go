package analysis_test

import (
	"testing"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func mustLogicalPath(t *testing.T, value string) domainpolicy.LogicalPath {
	t.Helper()
	path, err := domainpolicy.NewLogicalPath(value)
	if err != nil {
		t.Fatalf("NewLogicalPath(%q): %v", value, err)
	}
	return path
}

func zeroLogicalPath() domainpolicy.LogicalPath { return domainpolicy.LogicalPath{} }

func mustComponentName(t *testing.T, value string) domainpolicy.ComponentName {
	t.Helper()
	name, err := domainpolicy.NewComponentName(value)
	if err != nil {
		t.Fatalf("NewComponentName(%q): %v", value, err)
	}
	return name
}

func mustRuleID(t *testing.T, value string) domainpolicy.RuleID {
	t.Helper()
	id, err := domainpolicy.NewRuleID(value)
	if err != nil {
		t.Fatalf("NewRuleID(%q): %v", value, err)
	}
	return id
}

func mustCapabilityName(t *testing.T, value string) domainpolicy.CapabilityName {
	t.Helper()
	name, err := domainpolicy.NewCapabilityName(value)
	if err != nil {
		t.Fatalf("NewCapabilityName(%q): %v", value, err)
	}
	return name
}

func mustContextValue(t *testing.T, value string) domainpolicy.ContextValue {
	t.Helper()
	context, err := domainpolicy.NewContextValue(value)
	if err != nil {
		t.Fatalf("NewContextValue(%q): %v", value, err)
	}
	return context
}

func mustPolicyHash(t *testing.T, maxFindings int) domainpolicy.PolicyHash {
	t.Helper()
	selector, err := domainpolicy.ParseSelector("internal/**")
	if err != nil {
		t.Fatalf("ParseSelector: %v", err)
	}
	component, err := domainpolicy.NewPathComponent(mustComponentName(t, "application"), []domainpolicy.Selector{selector})
	if err != nil {
		t.Fatalf("NewPathComponent: %v", err)
	}
	limits, err := domainpolicy.NewLimits(maxFindings)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	plan, err := domainpolicy.NewPolicyPlan(domainpolicy.PolicyPlanInput{
		Components: []domainpolicy.Component{component},
		Limits:     limits,
	})
	if err != nil {
		t.Fatalf("NewPolicyPlan: %v", err)
	}
	return plan.Hash()
}

func mustAdapter(t *testing.T, id, version string) domainanalysis.AdapterIdentity {
	t.Helper()
	identity, err := domainanalysis.NewAdapterIdentity(id, version)
	if err != nil {
		t.Fatalf("NewAdapterIdentity: %v", err)
	}
	return identity
}

func mustCode(t *testing.T, value string) domainanalysis.Code {
	t.Helper()
	code, err := domainanalysis.NewCode(value)
	if err != nil {
		t.Fatalf("NewCode(%q): %v", value, err)
	}
	return code
}

func mustDependency(t *testing.T, id string, kind domainanalysis.DependencyKind) domainanalysis.Dependency {
	t.Helper()
	dependencyID, err := domainanalysis.NewDependencyID(id)
	if err != nil {
		t.Fatalf("NewDependencyID(%q): %v", id, err)
	}
	dependency, err := domainanalysis.NewDependency(dependencyID, kind)
	if err != nil {
		t.Fatalf("NewDependency: %v", err)
	}
	return dependency
}

func mustLocation(t *testing.T, path string, line int) domainanalysis.Location {
	t.Helper()
	location, err := domainanalysis.NewLocation(mustLogicalPath(t, path), line)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	return location
}

func mustMessage(t *testing.T, value string) domainanalysis.Message {
	t.Helper()
	message, err := domainanalysis.NewMessage(value)
	if err != nil {
		t.Fatalf("NewMessage(%q): %v", value, err)
	}
	return message
}

func mustSubject(t *testing.T) domainanalysis.Subject {
	t.Helper()
	sourceUnit := mustLogicalPath(t, "internal/app")
	sourceComponent := mustComponentName(t, "application")
	dependency := mustDependency(t, "example.com/legacy", domainanalysis.DependencyProject)
	rule := mustRuleID(t, "application-depends-inward")
	capability := mustCapabilityName(t, "shared-utilities")
	context := mustContextValue(t, "accounts")
	return domainanalysis.NewSubject(domainanalysis.SubjectInput{
		SourceUnit:      &sourceUnit,
		SourceComponent: &sourceComponent,
		Dependency:      &dependency,
		Rule:            &rule,
		Capability:      &capability,
		Context:         &context,
	})
}

func baseFindingInput(t *testing.T) domainanalysis.FindingInput {
	t.Helper()
	location := mustLocation(t, "internal/app/service.go", 12)
	message := mustMessage(t, "dependency is not allowed")
	return domainanalysis.FindingInput{
		Adapter:    mustAdapter(t, "go", "v1"),
		PolicyHash: mustPolicyHash(t, 100),
		State:      domainanalysis.StateViolation,
		Code:       mustCode(t, "dependency-not-allowed"),
		Subject:    mustSubject(t),
		Location:   &location,
		Message:    &message,
	}
}

func mustFinding(t *testing.T, input domainanalysis.FindingInput) domainanalysis.Finding {
	t.Helper()
	finding, err := domainanalysis.NewFinding(input)
	if err != nil {
		t.Fatalf("NewFinding: %v", err)
	}
	return finding
}
