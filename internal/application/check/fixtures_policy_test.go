package check_test

import (
	"testing"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func mustCode(t *testing.T, value string) domainanalysis.Code {
	t.Helper()
	code, err := domainanalysis.NewCode(value)
	if err != nil {
		t.Fatalf("NewCode(%q): %v", value, err)
	}
	return code
}

func mustLogicalPath(t *testing.T, value string) domainpolicy.LogicalPath {
	t.Helper()
	path, err := domainpolicy.NewLogicalPath(value)
	if err != nil {
		t.Fatalf("NewLogicalPath(%q): %v", value, err)
	}
	return path
}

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

func mustPathComponent(t *testing.T, name string, selectors ...string) domainpolicy.Component {
	t.Helper()
	parsed := make([]domainpolicy.Selector, 0, len(selectors))
	for _, value := range selectors {
		selector, err := domainpolicy.ParseSelector(value)
		if err != nil {
			t.Fatalf("ParseSelector(%q): %v", value, err)
		}
		parsed = append(parsed, selector)
	}
	component, err := domainpolicy.NewPathComponent(mustComponentName(t, name), parsed)
	if err != nil {
		t.Fatalf("NewPathComponent(%q): %v", name, err)
	}
	return component
}

func mustExactImportComponent(t *testing.T, name, importPath string) domainpolicy.Component {
	t.Helper()
	dependency, err := domainpolicy.NewDependencyRef(importPath)
	if err != nil {
		t.Fatalf("NewDependencyRef(%q): %v", importPath, err)
	}
	component, err := domainpolicy.NewExactImportComponent(mustComponentName(t, name), dependency)
	if err != nil {
		t.Fatalf("NewExactImportComponent(%q): %v", name, err)
	}
	return component
}

func mustRule(
	t *testing.T,
	id, from string,
	components []domainpolicy.TargetRef,
	kinds []domainpolicy.AllowedKind,
) domainpolicy.Rule {
	t.Helper()
	allow, err := domainpolicy.NewAllow(components, nil, kinds)
	if err != nil {
		t.Fatalf("NewAllow: %v", err)
	}
	rule, err := domainpolicy.NewRule(
		mustRuleID(t, id),
		mustComponentName(t, from),
		domainpolicy.RuleKindStandard,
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
	kinds []domainpolicy.AllowedKind,
) domainpolicy.Rule {
	t.Helper()
	names := make([]domainpolicy.CapabilityName, 0, len(capabilities))
	for _, capability := range capabilities {
		name, err := domainpolicy.NewCapabilityName(capability)
		if err != nil {
			t.Fatalf("NewCapabilityName(%q): %v", capability, err)
		}
		names = append(names, name)
	}
	allow, err := domainpolicy.NewAllow(nil, names, kinds)
	if err != nil {
		t.Fatalf("NewAllow: %v", err)
	}
	rule, err := domainpolicy.NewRule(
		mustRuleID(t, id),
		mustComponentName(t, from),
		domainpolicy.RuleKindStandard,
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
) domainpolicy.Capability {
	t.Helper()
	capabilityName, err := domainpolicy.NewCapabilityName(name)
	if err != nil {
		t.Fatalf("NewCapabilityName(%q): %v", name, err)
	}
	dependency, err := domainpolicy.NewDependencyRef(packagePath)
	if err != nil {
		t.Fatalf("NewDependencyRef(%q): %v", packagePath, err)
	}
	capability, err := domainpolicy.NewCapability(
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
	components []domainpolicy.Component,
	rules []domainpolicy.Rule,
	capabilities []domainpolicy.Capability,
) domainpolicy.PolicyPlan {
	t.Helper()
	limits, err := domainpolicy.NewLimits(maxFindings)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	plan, err := domainpolicy.NewPolicyPlan(domainpolicy.PolicyPlanInput{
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

func denyPlan(t *testing.T, maxFindings int) domainpolicy.PolicyPlan {
	t.Helper()
	return mustPlan(t, maxFindings,
		[]domainpolicy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "domain", "internal/domain/**"),
		},
		[]domainpolicy.Rule{
			mustRule(t, "app-deps", "app", nil, nil),
			mustRule(t, "domain-pure", "domain", nil, nil),
		},
		nil,
	)
}

func allowPlan(t *testing.T, maxFindings int) domainpolicy.PolicyPlan {
	t.Helper()
	return mustPlan(t, maxFindings,
		[]domainpolicy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "domain", "internal/domain/**"),
		},
		[]domainpolicy.Rule{
			mustRule(t, "app-deps", "app",
				[]domainpolicy.TargetRef{domainpolicy.NewComponentTargetRef(mustComponentName(t, "domain"))},
				[]domainpolicy.AllowedKind{domainpolicy.AllowedKindProject}),
			mustRule(t, "domain-pure", "domain", nil, nil),
		},
		nil,
	)
}
