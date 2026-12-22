package policy_test

import (
	"testing"
	"time"

	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func TestNewPolicyPlanRejectsInvalidSemantics(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*domainpolicy.PolicyPlanInput)
	}{
		{
			name: "duplicate component",
			mutate: func(input *domainpolicy.PolicyPlanInput) {
				input.Components = append(input.Components, input.Components[0])
			},
		},
		{
			name: "rule from missing component",
			mutate: func(input *domainpolicy.PolicyPlanInput) {
				input.Rules[0] = mustRule(t, mustRuleID(t, "domain-is-pure"),
					mustComponentName(t, "missing"), input.Rules[0].Kind(), input.Rules[0].Allow())
			},
		},
		{
			name: "duplicate source rule",
			mutate: func(input *domainpolicy.PolicyPlanInput) {
				input.Rules = append(input.Rules, mustRule(t, mustRuleID(t, "domain-duplicate"),
					mustComponentName(t, "domain"), input.Rules[0].Kind(), input.Rules[0].Allow()))
			},
		},
		{
			name: "capability target missing",
			mutate: func(input *domainpolicy.PolicyPlanInput) {
				input.Capabilities[0] = mustCapability(t,
					mustCapabilityName(t, "shared-utilities"), mustComponentName(t, "missing"),
					"example.com/service/pkg/shared", []string{"IsAlphaNumeric"},
					"Deterministic value transformations.", "platform-team", "ARCH-123")
			},
		},
		{
			name: "exception source missing",
			mutate: func(input *domainpolicy.PolicyPlanInput) {
				input.Exceptions[0] = mustException(t,
					mustExceptionID(t, "legacy-import"), mustComponentName(t, "missing"),
					mustDependencyRef(t, "example.com/legacy"), "2027-01-31")
			},
		},
		{
			name: "duplicate exact import",
			mutate: func(input *domainpolicy.PolicyPlanInput) {
				exact, err := domainpolicy.NewExactImportComponent(mustComponentName(t, "other-import"),
					mustDependencyRef(t, "example.com/library"))
				if err != nil {
					t.Fatalf("NewExactImportComponent: %v", err)
				}
				duplicate, err := domainpolicy.NewExactImportComponent(mustComponentName(t, "duplicate-import"),
					mustDependencyRef(t, "example.com/library"))
				if err != nil {
					t.Fatalf("NewExactImportComponent: %v", err)
				}
				input.Components = append(input.Components, exact, duplicate)
			},
		},
		{
			name: "authoritative contexts without capture",
			mutate: func(input *domainpolicy.PolicyPlanInput) {
				app := input.Components[0].Name()
				domain := input.Components[1].Name()
				infra := input.Components[2].Name()
				appComponent, err := domainpolicy.NewPathComponent(app, []domainpolicy.Selector{mustSelector(t, "internal/app/**")})
				if err != nil {
					t.Fatalf("NewPathComponent: %v", err)
				}
				domainComponent, err := domainpolicy.NewPathComponent(domain, []domainpolicy.Selector{mustSelector(t, "internal/domain/**")})
				if err != nil {
					t.Fatalf("NewPathComponent: %v", err)
				}
				infraComponent, err := domainpolicy.NewPathComponent(infra, []domainpolicy.Selector{mustSelector(t, "internal/infrastructure/**")})
				if err != nil {
					t.Fatalf("NewPathComponent: %v", err)
				}
				sharedComponent, err := domainpolicy.NewPathComponent(mustComponentName(t, "shared"),
					[]domainpolicy.Selector{mustSelector(t, "pkg/shared/**")})
				if err != nil {
					t.Fatalf("NewPathComponent: %v", err)
				}
				input.Components = []domainpolicy.Component{appComponent, domainComponent, infraComponent, sharedComponent}
			},
		},
		{
			name: "capability shadowed by broad allow",
			mutate: func(input *domainpolicy.PolicyPlanInput) {
				app := input.Components[0].Name()
				domain := input.Components[1].Name()
				shared := mustComponentName(t, "shared")
				input.Rules[1] = mustRule(t, mustRuleID(t, "application-depends-inward"), app, domainpolicy.RuleKindStandard,
					mustAllow(t, []domainpolicy.TargetRef{
						domainpolicy.NewComponentTargetRef(domain),
						domainpolicy.NewComponentTargetRef(shared),
					}, []domainpolicy.CapabilityName{mustCapabilityName(t, "shared-utilities")}, nil))
			},
		},
		{
			name: "capability shadowed by wildcard",
			mutate: func(input *domainpolicy.PolicyPlanInput) {
				app := input.Components[0].Name()
				input.Rules[1] = mustRule(t, mustRuleID(t, "application-depends-inward"), app,
					domainpolicy.RuleKindComposition,
					mustAllow(t, []domainpolicy.TargetRef{domainpolicy.NewAllFirstPartyTargetRef()},
						[]domainpolicy.CapabilityName{mustCapabilityName(t, "shared-utilities")}, nil))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := basePlanInput(t)
			tt.mutate(&input)
			if _, err := domainpolicy.NewPolicyPlan(input); err == nil {
				t.Fatal("NewPolicyPlan succeeded")
			}
		})
	}
}

func TestExceptionExpiryIsInclusiveThroughUTCDate(t *testing.T) {
	exception := mustException(t, mustExceptionID(t, "legacy-import"),
		mustComponentName(t, "application"), mustDependencyRef(t, "example.com/legacy"), "2027-01-31")

	if !exception.ActiveAt(time.Date(2027, 1, 31, 23, 59, 59, 0, time.UTC)) {
		t.Fatal("exception was inactive on its final UTC date")
	}
	if exception.ActiveAt(time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("exception remained active after its final UTC date")
	}
}

func TestRuleKindParsing(t *testing.T) {
	for _, value := range []string{"standard", "composition", "technical"} {
		kind, err := domainpolicy.ParseRuleKind(value)
		if err != nil {
			t.Fatalf("ParseRuleKind(%q): %v", value, err)
		}
		if kind.String() != value {
			t.Fatalf("ParseRuleKind(%q).String() = %q", value, kind)
		}
	}
	if _, err := domainpolicy.ParseRuleKind(""); err == nil {
		t.Fatal("empty rule kind succeeded")
	}
	if _, err := domainpolicy.ParseRuleKind("compose"); err == nil {
		t.Fatal("unknown rule kind succeeded")
	}
}

func TestWildcardTargetRequiresCompositionOrTechnicalRule(t *testing.T) {
	allowed := []domainpolicy.RuleKind{domainpolicy.RuleKindComposition, domainpolicy.RuleKindTechnical}
	t.Run(string(domainpolicy.RuleKindStandard), func(t *testing.T) {
		if _, err := domainpolicy.NewPolicyPlan(wildcardPlanInput(t, domainpolicy.RuleKindStandard)); err == nil {
			t.Fatal("policy with a standard wildcard rule succeeded")
		}
	})
	for _, kind := range allowed {
		t.Run(string(kind), func(t *testing.T) {
			plan := mustPlan(t, wildcardPlanInput(t, kind))
			if plan.Hash().IsZero() {
				t.Fatal("wildcard plan has no policy hash")
			}
		})
	}
}

func TestFirstPartyComponentsExcludeExactImports(t *testing.T) {
	plan := mustPlan(t, wildcardPlanInput(t, domainpolicy.RuleKindComposition))

	names := make(map[string]bool)
	for _, component := range plan.Components() {
		if component.IsExactImport() {
			continue
		}
		names[component.Name().String()] = true
	}
	firstParty := plan.FirstPartyComponents()
	if len(firstParty) != len(names) {
		t.Fatalf("FirstPartyComponents() = %v, want %d path components", firstParty, len(names))
	}
	for _, name := range firstParty {
		if !names[name.String()] {
			t.Fatalf("FirstPartyComponents() includes non-first-party %q", name)
		}
		if name.String() == "external" {
			t.Fatal("FirstPartyComponents() includes an exact-import component")
		}
	}
}

func TestContextsAndLimitsRejectInvalidValues(t *testing.T) {
	if _, err := domainpolicy.DeclareContexts(nil); err == nil {
		t.Fatal("empty declared contexts succeeded")
	}
	duplicate := mustContextName(t, "accounts")
	if _, err := domainpolicy.DeclareContexts([]domainpolicy.ContextName{duplicate, duplicate}); err == nil {
		t.Fatal("duplicate declared contexts succeeded")
	}
	if _, err := domainpolicy.NewLimits(0); err == nil {
		t.Fatal("zero findings limit succeeded")
	}
}
