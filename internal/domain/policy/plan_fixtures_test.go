package policy_test

import (
	"testing"

	"github.com/soulcodex/valado/internal/domain/policy"
)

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

func mustContextName(t *testing.T, value string) policy.ContextName {
	t.Helper()
	name, err := policy.NewContextName(value)
	if err != nil {
		t.Fatalf("NewContextName(%q): %v", value, err)
	}
	return name
}

func mustExceptionID(t *testing.T, value string) policy.ExceptionID {
	t.Helper()
	id, err := policy.NewExceptionID(value)
	if err != nil {
		t.Fatalf("NewExceptionID(%q): %v", value, err)
	}
	return id
}

func mustDependencyRef(t *testing.T, value string) policy.DependencyRef {
	t.Helper()
	ref, err := policy.NewDependencyRef(value)
	if err != nil {
		t.Fatalf("NewDependencyRef(%q): %v", value, err)
	}
	return ref
}

func mustPlan(t *testing.T, input policy.PolicyPlanInput) policy.PolicyPlan {
	t.Helper()
	plan, err := policy.NewPolicyPlan(input)
	if err != nil {
		t.Fatalf("NewPolicyPlan: %v", err)
	}
	return plan
}

func mustCapability(t *testing.T, name policy.CapabilityName, target policy.ComponentName, pkg string, functions []string, reason, owner, reference string) policy.Capability {
	t.Helper()
	capability, err := policy.NewCapability(name, target, mustDependencyRef(t, pkg), functions, reason, owner, reference)
	if err != nil {
		t.Fatalf("NewCapability: %v", err)
	}
	return capability
}

func mustRule(t *testing.T, id policy.RuleID, from policy.ComponentName, priority int, kind policy.RuleKind, allow policy.Allow) policy.Rule {
	t.Helper()
	rule, err := policy.NewRule(id, from, priority, kind, allow)
	if err != nil {
		t.Fatalf("NewRule: %v", err)
	}
	return rule
}

func mustAllow(t *testing.T, components []policy.TargetRef, capabilities []policy.CapabilityName, kinds []policy.AllowedKind) policy.Allow {
	t.Helper()
	allow, err := policy.NewAllow(components, capabilities, kinds)
	if err != nil {
		t.Fatalf("NewAllow: %v", err)
	}
	return allow
}

func mustException(t *testing.T, id policy.ExceptionID, source policy.ComponentName, dependency policy.DependencyRef, expiresOn string) policy.Exception {
	t.Helper()
	exception, err := policy.NewException(
		id,
		source,
		dependency,
		"Remove the temporary dependency.",
		"platform-team",
		"ARCH-123",
		expiresOn,
	)
	if err != nil {
		t.Fatalf("NewException: %v", err)
	}
	return exception
}

func basePlanInput(t *testing.T) policy.PolicyPlanInput {
	t.Helper()

	app := mustComponentName(t, "application")
	domain := mustComponentName(t, "domain")
	infra := mustComponentName(t, "infrastructure")
	shared := mustComponentName(t, "shared")
	capability := mustCapabilityName(t, "shared-utilities")
	contexts, err := policy.DeclareContexts([]policy.ContextName{
		mustContextName(t, "accounts"),
		mustContextName(t, "identity"),
	})
	if err != nil {
		t.Fatalf("DeclareContexts: %v", err)
	}
	limits, err := policy.NewLimits(100)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}

	appComponent, err := policy.NewPathComponent(app, []policy.Selector{
		mustSelector(t, "internal/app/**"),
	})
	if err != nil {
		t.Fatalf("NewPathComponent(application): %v", err)
	}
	domainComponent, err := policy.NewPathComponent(domain, []policy.Selector{
		mustSelector(t, "internal/{context}/domain"),
	})
	if err != nil {
		t.Fatalf("NewPathComponent(domain): %v", err)
	}
	infraComponent, err := policy.NewPathComponent(infra, []policy.Selector{
		mustSelector(t, "internal/{context}/infrastructure"),
	})
	if err != nil {
		t.Fatalf("NewPathComponent(infrastructure): %v", err)
	}
	sharedComponent, err := policy.NewPathComponent(shared, []policy.Selector{
		mustSelector(t, "pkg/shared/**"),
	})
	if err != nil {
		t.Fatalf("NewPathComponent(shared): %v", err)
	}

	return policy.PolicyPlanInput{
		Components: []policy.Component{appComponent, domainComponent, infraComponent, sharedComponent},
		Rules: []policy.Rule{
			mustRule(t, mustRuleID(t, "domain-is-pure"), domain, 20, policy.RuleKindStandard, mustAllow(t,
				[]policy.TargetRef{
					policy.NewSameTargetRef(domain),
				},
				[]policy.CapabilityName{capability},
				[]policy.AllowedKind{policy.AllowedKindStandardLibrary},
			)),
			mustRule(t, mustRuleID(t, "application-depends-inward"), app, 10, policy.RuleKindStandard, mustAllow(t,
				[]policy.TargetRef{
					policy.NewComponentTargetRef(domain),
					policy.NewComponentTargetRef(infra),
				},
				nil,
				[]policy.AllowedKind{policy.AllowedKindStandardLibrary},
			)),
		},
		Capabilities: []policy.Capability{
			mustCapability(t, capability, shared, "example.com/service/pkg/shared",
				[]string{"IsAlphaNumeric", "MillisToTime"},
				"Deterministic value transformations.",
				"platform-team",
				"ARCH-123",
			),
		},
		Exceptions: []policy.Exception{
			mustException(t, mustExceptionID(t, "legacy-import"), app,
				mustDependencyRef(t, "example.com/legacy"), "2027-01-31"),
		},
		Contexts: contexts,
		Limits:   limits,
	}
}

func wildcardPlanInput(t *testing.T, kind policy.RuleKind) policy.PolicyPlanInput {
	t.Helper()

	app := mustComponentName(t, "application")
	domain := mustComponentName(t, "domain")
	appComponent, err := policy.NewPathComponent(app, []policy.Selector{mustSelector(t, "internal/app/**")})
	if err != nil {
		t.Fatalf("NewPathComponent(application): %v", err)
	}
	domainComponent, err := policy.NewPathComponent(domain, []policy.Selector{mustSelector(t, "internal/domain/**")})
	if err != nil {
		t.Fatalf("NewPathComponent(domain): %v", err)
	}
	exactComponent, err := policy.NewExactImportComponent(mustComponentName(t, "external"),
		mustDependencyRef(t, "example.com/external"))
	if err != nil {
		t.Fatalf("NewExactImportComponent: %v", err)
	}
	limits, err := policy.NewLimits(10)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	return policy.PolicyPlanInput{
		Components: []policy.Component{appComponent, domainComponent, exactComponent},
		Rules: []policy.Rule{
			mustRule(t, mustRuleID(t, "application-composes"), app, 0, kind,
				mustAllow(t, []policy.TargetRef{policy.NewAllFirstPartyTargetRef()}, nil, nil)),
		},
		Limits: limits,
	}
}
