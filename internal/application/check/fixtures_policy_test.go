package check_test

import (
	"testing"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

func mustCode(t *testing.T, value string) domainanalysis.Code {
	t.Helper()
	code, err := domainanalysis.NewCode(value)
	if err != nil {
		t.Fatalf("NewCode(%q): %v", value, err)
	}
	return code
}

func mustLogicalPath(t *testing.T, value string) policy.LogicalPath {
	t.Helper()
	path, err := policy.NewLogicalPath(value)
	if err != nil {
		t.Fatalf("NewLogicalPath(%q): %v", value, err)
	}
	return path
}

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

func mustPathComponent(t *testing.T, name string, selectors ...string) policy.Component {
	t.Helper()
	parsed := make([]policy.Selector, 0, len(selectors))
	for _, value := range selectors {
		selector, err := policy.ParseSelector(value)
		if err != nil {
			t.Fatalf("ParseSelector(%q): %v", value, err)
		}
		parsed = append(parsed, selector)
	}
	component, err := policy.NewPathComponent(mustComponentName(t, name), parsed)
	if err != nil {
		t.Fatalf("NewPathComponent(%q): %v", name, err)
	}
	return component
}

func mustExactImportComponent(t *testing.T, name, importPath string) policy.Component {
	t.Helper()
	dependency, err := policy.NewDependencyRef(importPath)
	if err != nil {
		t.Fatalf("NewDependencyRef(%q): %v", importPath, err)
	}
	component, err := policy.NewExactImportComponent(mustComponentName(t, name), dependency)
	if err != nil {
		t.Fatalf("NewExactImportComponent(%q): %v", name, err)
	}
	return component
}

func mustRule(
	t *testing.T,
	id, from string,
	components []policy.TargetRef,
	kinds []policy.AllowedKind,
) policy.Rule {
	t.Helper()
	allow, err := policy.NewAllow(components, nil, kinds)
	if err != nil {
		t.Fatalf("NewAllow: %v", err)
	}
	rule, err := policy.NewRule(
		mustRuleID(t, id),
		mustComponentName(t, from),
		0,
		policy.RuleKindStandard,
		allow,
	)
	if err != nil {
		t.Fatalf("NewRule: %v", err)
	}
	return rule
}

func mustCapabilityRule(
	t *testing.T,
	id, from string,
	capabilities []string,
	kinds []policy.AllowedKind,
) policy.Rule {
	t.Helper()
	names := make([]policy.CapabilityName, 0, len(capabilities))
	for _, capability := range capabilities {
		name, err := policy.NewCapabilityName(capability)
		if err != nil {
			t.Fatalf("NewCapabilityName(%q): %v", capability, err)
		}
		names = append(names, name)
	}
	allow, err := policy.NewAllow(nil, names, kinds)
	if err != nil {
		t.Fatalf("NewAllow: %v", err)
	}
	rule, err := policy.NewRule(
		mustRuleID(t, id),
		mustComponentName(t, from),
		0,
		policy.RuleKindStandard,
		allow,
	)
	if err != nil {
		t.Fatalf("NewRule: %v", err)
	}
	return rule
}

func mustCapability(
	t *testing.T,
	name, target, packagePath string,
	functions []string,
) policy.Capability {
	t.Helper()
	capabilityName, err := policy.NewCapabilityName(name)
	if err != nil {
		t.Fatalf("NewCapabilityName(%q): %v", name, err)
	}
	dependency, err := policy.NewDependencyRef(packagePath)
	if err != nil {
		t.Fatalf("NewDependencyRef(%q): %v", packagePath, err)
	}
	capability, err := policy.NewCapability(
		capabilityName,
		mustComponentName(t, target),
		dependency,
		functions,
		"Invoke the declared capability.",
		"platform-team",
		"ARCH-10",
	)
	if err != nil {
		t.Fatalf("NewCapability: %v", err)
	}
	return capability
}

func mustPlan(
	t *testing.T,
	maxFindings int,
	components []policy.Component,
	rules []policy.Rule,
	capabilities []policy.Capability,
) policy.PolicyPlan {
	t.Helper()
	limits, err := policy.NewLimits(maxFindings)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	plan, err := policy.NewPolicyPlan(policy.PolicyPlanInput{
		Components:   components,
		Rules:        rules,
		Capabilities: capabilities,
		Limits:       limits,
	})
	if err != nil {
		t.Fatalf("NewPolicyPlan: %v", err)
	}
	return plan
}

func denyPlan(t *testing.T, maxFindings int) policy.PolicyPlan {
	t.Helper()
	return mustPlan(t, maxFindings,
		[]policy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "domain", "internal/domain/**"),
		},
		[]policy.Rule{
			mustRule(t, "app-deps", "app", nil, nil),
			mustRule(t, "domain-pure", "domain", nil, nil),
		},
		nil,
	)
}

func allowPlan(t *testing.T, maxFindings int) policy.PolicyPlan {
	t.Helper()
	return mustPlan(t, maxFindings,
		[]policy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "domain", "internal/domain/**"),
		},
		[]policy.Rule{
			mustRule(t, "app-deps", "app",
				[]policy.TargetRef{policy.NewComponentTargetRef(mustComponentName(t, "domain"))},
				[]policy.AllowedKind{policy.AllowedKindProject}),
			mustRule(t, "domain-pure", "domain", nil, nil),
		},
		nil,
	)
}
