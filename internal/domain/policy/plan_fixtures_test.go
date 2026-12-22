package policy_test

import (
	"testing"

	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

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

func mustContextName(t *testing.T, value string) domainpolicy.ContextName {
	t.Helper()
	name, err := domainpolicy.NewContextName(value)
	if err != nil {
		t.Fatalf("NewContextName(%q): %v", value, err)
	}
	return name
}

func mustExceptionID(t *testing.T, value string) domainpolicy.ExceptionID {
	t.Helper()
	id, err := domainpolicy.NewExceptionID(value)
	if err != nil {
		t.Fatalf("NewExceptionID(%q): %v", value, err)
	}
	return id
}

func mustDependencyRef(t *testing.T, value string) domainpolicy.DependencyRef {
	t.Helper()
	ref, err := domainpolicy.NewDependencyRef(value)
	if err != nil {
		t.Fatalf("NewDependencyRef(%q): %v", value, err)
	}
	return ref
}

func mustPlan(t *testing.T, input domainpolicy.PolicyPlanInput) domainpolicy.PolicyPlan {
	t.Helper()
	plan, err := domainpolicy.NewPolicyPlan(input)
	if err != nil {
		t.Fatalf("NewPolicyPlan: %v", err)
	}
	return plan
}

func mustCapability(t *testing.T, name domainpolicy.CapabilityName, target domainpolicy.ComponentName, pkg string, functions []string, reason, owner, reference string) domainpolicy.Capability {
	t.Helper()
	capability, err := domainpolicy.NewCapability(name, target, mustDependencyRef(t, pkg), functions, reason, owner, reference)
	if err != nil {
		t.Fatalf("NewCapability: %v", err)
	}
	return capability
}

func mustRule(t *testing.T, id domainpolicy.RuleID, from domainpolicy.ComponentName, kind domainpolicy.RuleKind, allow domainpolicy.Allow) domainpolicy.Rule {
	t.Helper()
	rule, err := domainpolicy.NewRule(id, from, kind, allow)
	if err != nil {
		t.Fatalf("NewRule: %v", err)
	}
	return rule
}

func mustAllow(t *testing.T, components []domainpolicy.TargetRef, capabilities []domainpolicy.CapabilityName, kinds []domainpolicy.AllowedKind) domainpolicy.Allow {
	t.Helper()
	allow, err := domainpolicy.NewAllow(components, capabilities, kinds)
	if err != nil {
		t.Fatalf("NewAllow: %v", err)
	}
	return allow
}

func mustException(t *testing.T, id domainpolicy.ExceptionID, source domainpolicy.ComponentName, dependency domainpolicy.DependencyRef, expiresOn string) domainpolicy.Exception {
	t.Helper()
	exception, err := domainpolicy.NewException(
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

func basePlanInput(t *testing.T) domainpolicy.PolicyPlanInput {
	t.Helper()

	app := mustComponentName(t, "application")
	domain := mustComponentName(t, "domain")
	infra := mustComponentName(t, "infrastructure")
	shared := mustComponentName(t, "shared")
	capability := mustCapabilityName(t, "shared-utilities")
	contexts, err := domainpolicy.DeclareContexts([]domainpolicy.ContextName{
		mustContextName(t, "accounts"),
		mustContextName(t, "identity"),
	})
	if err != nil {
		t.Fatalf("DeclareContexts: %v", err)
	}
	limits, err := domainpolicy.NewLimits(100)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}

	appComponent, err := domainpolicy.NewPathComponent(app, []domainpolicy.Selector{
		mustSelector(t, "internal/app/**"),
	})
	if err != nil {
		t.Fatalf("NewPathComponent(application): %v", err)
	}
	domainComponent, err := domainpolicy.NewPathComponent(domain, []domainpolicy.Selector{
		mustSelector(t, "internal/{context}/domain"),
	})
	if err != nil {
		t.Fatalf("NewPathComponent(domain): %v", err)
	}
	infraComponent, err := domainpolicy.NewPathComponent(infra, []domainpolicy.Selector{
		mustSelector(t, "internal/{context}/infrastructure"),
	})
	if err != nil {
		t.Fatalf("NewPathComponent(infrastructure): %v", err)
	}
	sharedComponent, err := domainpolicy.NewPathComponent(shared, []domainpolicy.Selector{
		mustSelector(t, "pkg/shared/**"),
	})
	if err != nil {
		t.Fatalf("NewPathComponent(shared): %v", err)
	}

	return domainpolicy.PolicyPlanInput{
		Components: []domainpolicy.Component{appComponent, domainComponent, infraComponent, sharedComponent},
		Rules: []domainpolicy.Rule{
			mustRule(t, mustRuleID(t, "domain-is-pure"), domain, domainpolicy.RuleKindStandard, mustAllow(t,
				[]domainpolicy.TargetRef{
					domainpolicy.NewSameTargetRef(domain),
				},
				[]domainpolicy.CapabilityName{capability},
				[]domainpolicy.AllowedKind{domainpolicy.AllowedKindStandardLibrary},
			)),
			mustRule(t, mustRuleID(t, "application-depends-inward"), app, domainpolicy.RuleKindStandard, mustAllow(t,
				[]domainpolicy.TargetRef{
					domainpolicy.NewComponentTargetRef(domain),
					domainpolicy.NewComponentTargetRef(infra),
				},
				nil,
				[]domainpolicy.AllowedKind{domainpolicy.AllowedKindStandardLibrary},
			)),
		},
		Capabilities: []domainpolicy.Capability{
			mustCapability(t, capability, shared, "example.com/service/pkg/shared",
				[]string{"IsAlphaNumeric", "MillisToTime"},
				"Deterministic value transformations.",
				"platform-team",
				"ARCH-123",
			),
		},
		Exceptions: []domainpolicy.Exception{
			mustException(t, mustExceptionID(t, "legacy-import"), app,
				mustDependencyRef(t, "example.com/legacy"), "2027-01-31"),
		},
		Contexts: contexts,
		Limits:   limits,
	}
}

func wildcardPlanInput(t *testing.T, kind domainpolicy.RuleKind) domainpolicy.PolicyPlanInput {
	t.Helper()

	app := mustComponentName(t, "application")
	domain := mustComponentName(t, "domain")
	appComponent, err := domainpolicy.NewPathComponent(app, []domainpolicy.Selector{mustSelector(t, "internal/app/**")})
	if err != nil {
		t.Fatalf("NewPathComponent(application): %v", err)
	}
	domainComponent, err := domainpolicy.NewPathComponent(domain, []domainpolicy.Selector{mustSelector(t, "internal/domain/**")})
	if err != nil {
		t.Fatalf("NewPathComponent(domain): %v", err)
	}
	exactComponent, err := domainpolicy.NewExactImportComponent(mustComponentName(t, "external"),
		mustDependencyRef(t, "example.com/external"))
	if err != nil {
		t.Fatalf("NewExactImportComponent: %v", err)
	}
	limits, err := domainpolicy.NewLimits(10)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	return domainpolicy.PolicyPlanInput{
		Components: []domainpolicy.Component{appComponent, domainComponent, exactComponent},
		Rules: []domainpolicy.Rule{
			mustRule(t, mustRuleID(t, "application-composes"), app, kind,
				mustAllow(t, []domainpolicy.TargetRef{domainpolicy.NewAllFirstPartyTargetRef()}, nil, nil)),
		},
		Limits: limits,
	}
}
