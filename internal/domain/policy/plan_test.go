package policy_test

import (
	"strings"
	"testing"
	"time"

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

func TestRepositoryTargetSeparatesPhysicalPathsFromProvenance(t *testing.T) {
	target, err := policy.NewRepositoryTarget(
		"/work/service",
		"/work/service/policies/valado.yaml",
		"policies/valado.yaml",
	)
	if err != nil {
		t.Fatalf("NewRepositoryTarget: %v", err)
	}
	if target.Root() != "/work/service" {
		t.Fatalf("Root() = %q", target.Root())
	}
	if target.Config() != "/work/service/policies/valado.yaml" {
		t.Fatalf("Config() = %q", target.Config())
	}
	if target.ConfigProvenance().String() != "policies/valado.yaml" {
		t.Fatalf("ConfigProvenance() = %q", target.ConfigProvenance())
	}
}

func TestRepositoryTargetRejectsUnsafeInput(t *testing.T) {
	tests := []struct {
		name       string
		root       string
		config     string
		provenance string
	}{
		{name: "relative root", root: "service", config: "/work/service/valado.yaml", provenance: "valado.yaml"},
		{name: "relative config", root: "/work/service", config: "valado.yaml", provenance: "valado.yaml"},
		{name: "config outside root", root: "/work/service", config: "/work/other/valado.yaml", provenance: "valado.yaml"},
		{name: "mismatched provenance", root: "/work/service", config: "/work/service/policies/valado.yaml", provenance: "valado.yaml"},
		{name: "absolute provenance", root: "/work/service", config: "/work/service/valado.yaml", provenance: "/work/service/valado.yaml"},
		{name: "dot provenance", root: "/work/service", config: "/work/service/valado.yaml", provenance: "./valado.yaml"},
		{name: "root provenance", root: "/work/service", config: "/work/service/valado.yaml", provenance: "."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := policy.NewRepositoryTarget(tt.root, tt.config, tt.provenance); err == nil {
				t.Fatal("NewRepositoryTarget succeeded")
			}
		})
	}
}

func TestPolicyHashKnownAnswer(t *testing.T) {
	component, err := policy.NewPathComponent(mustComponentName(t, "application"),
		[]policy.Selector{mustSelector(t, "internal/**")})
	if err != nil {
		t.Fatalf("NewPathComponent: %v", err)
	}
	limits, err := policy.NewLimits(100)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	plan := mustPlan(t, policy.PolicyPlanInput{
		Components: []policy.Component{component},
		Limits:     limits,
	})
	const want = "887ebe56e0f74b349a3cfdb76c9ecc464fde8dd3f95987a3745ef94d5d07a2cd"
	if got := plan.Hash().String(); got != want {
		t.Fatalf("policy hash = %s, want %s", got, want)
	}
}

func TestPolicyHashRepresentsRootSelectorExplicitly(t *testing.T) {
	limits, err := policy.NewLimits(100)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	rootComponent, err := policy.NewPathComponent(mustComponentName(t, "root"),
		[]policy.Selector{mustSelector(t, ".")})
	if err != nil {
		t.Fatalf("NewPathComponent(root): %v", err)
	}
	globstarComponent, err := policy.NewPathComponent(mustComponentName(t, "root"),
		[]policy.Selector{mustSelector(t, "**")})
	if err != nil {
		t.Fatalf("NewPathComponent(globstar): %v", err)
	}
	rootPlan := mustPlan(t, policy.PolicyPlanInput{
		Components: []policy.Component{rootComponent},
		Limits:     limits,
	})
	globstarPlan := mustPlan(t, policy.PolicyPlanInput{
		Components: []policy.Component{globstarComponent},
		Limits:     limits,
	})
	if rootPlan.Hash().IsZero() || globstarPlan.Hash().IsZero() {
		t.Fatal("root policy hash is zero")
	}
	if rootPlan.Hash() == globstarPlan.Hash() {
		t.Fatal("root and globstar selectors produced the same policy hash")
	}
	components := rootPlan.Semantic().Components
	if len(components) != 1 || len(components[0].Paths) != 1 || components[0].Paths[0] != "." {
		t.Fatalf("root semantic component = %+v, want path .", components)
	}
}

func TestPolicyHashCanonicalizesOrdering(t *testing.T) {
	input := basePlanInput(t)
	first := mustPlan(t, input)

	reordered := basePlanInput(t)
	reordered.Components[0], reordered.Components[2] = reordered.Components[2], reordered.Components[0]
	reordered.Rules[0], reordered.Rules[1] = reordered.Rules[1], reordered.Rules[0]
	reordered.Capabilities[0] = mustCapability(t, mustCapabilityName(t, "shared-utilities"),
		mustComponentName(t, "shared"), "example.com/service/pkg/shared",
		[]string{"MillisToTime", "IsAlphaNumeric"},
		"Deterministic value transformations.", "platform-team", "ARCH-123")
	second := mustPlan(t, reordered)

	firstHash := first.Hash()
	if len(firstHash.String()) != 64 {
		t.Fatalf("policy hash length = %d, want 64", len(firstHash.String()))
	}
	if strings.ToLower(firstHash.String()) != firstHash.String() {
		t.Fatalf("policy hash is not lowercase: %q", firstHash)
	}
	if firstHash != second.Hash() {
		t.Fatalf("reordered plans hash differently: %s != %s", firstHash, second.Hash())
	}
}

func TestPolicyHashIncludesSemanticPolicyFields(t *testing.T) {
	base := mustPlan(t, basePlanInput(t)).Hash()

	domain := mustComponentName(t, "domain")
	shared := mustComponentName(t, "shared")
	capabilityName := mustCapabilityName(t, "shared-utilities")
	app := mustComponentName(t, "application")

	mutations := map[string]func(*policy.PolicyPlanInput){
		"capability reason": func(input *policy.PolicyPlanInput) {
			input.Capabilities[0] = mustCapability(t, capabilityName, shared,
				"example.com/service/pkg/shared", []string{"IsAlphaNumeric", "MillisToTime"},
				"Changed reason.", "platform-team", "ARCH-123")
		},
		"capability owner": func(input *policy.PolicyPlanInput) {
			input.Capabilities[0] = mustCapability(t, capabilityName, shared,
				"example.com/service/pkg/shared", []string{"IsAlphaNumeric", "MillisToTime"},
				"Deterministic value transformations.", "other-team", "ARCH-123")
		},
		"capability reference": func(input *policy.PolicyPlanInput) {
			input.Capabilities[0] = mustCapability(t, capabilityName, shared,
				"example.com/service/pkg/shared", []string{"IsAlphaNumeric", "MillisToTime"},
				"Deterministic value transformations.", "platform-team", "ARCH-456")
		},
		"capability functions": func(input *policy.PolicyPlanInput) {
			input.Capabilities[0] = mustCapability(t, capabilityName, shared,
				"example.com/service/pkg/shared", []string{"IsAlphaNumeric"},
				"Deterministic value transformations.", "platform-team", "ARCH-123")
		},
		"exception expiry": func(input *policy.PolicyPlanInput) {
			input.Exceptions[0] = mustException(t, mustExceptionID(t, "legacy-import"), app,
				mustDependencyRef(t, "example.com/legacy"), "2027-02-01")
		},
		"contexts": func(input *policy.PolicyPlanInput) {
			contexts, err := policy.DeclareContexts([]policy.ContextName{
				mustContextName(t, "accounts"),
				mustContextName(t, "billing"),
			})
			if err != nil {
				t.Fatalf("DeclareContexts: %v", err)
			}
			input.Contexts = contexts
		},
		"max findings": func(input *policy.PolicyPlanInput) {
			limits, err := policy.NewLimits(101)
			if err != nil {
				t.Fatalf("NewLimits: %v", err)
			}
			input.Limits = limits
		},
		"rule priority": func(input *policy.PolicyPlanInput) {
			input.Rules[0] = mustRule(t, mustRuleID(t, "domain-is-pure"), domain, 21, input.Rules[0].Kind(),
				input.Rules[0].Allow())
		},
		"rule kind": func(input *policy.PolicyPlanInput) {
			input.Rules[0] = mustRule(t, input.Rules[0].ID(), input.Rules[0].From(),
				input.Rules[0].Priority(), policy.RuleKindComposition, input.Rules[0].Allow())
		},
	}

	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			input := basePlanInput(t)
			mutate(&input)
			if hash := mustPlan(t, input).Hash(); hash == base {
				t.Fatalf("semantic change %q preserved policy hash %s", name, base)
			}
		})
	}
}

func TestPolicyPlanIsImmutable(t *testing.T) {
	input := basePlanInput(t)
	plan := mustPlan(t, input)
	originalHash := plan.Hash()

	input.Components[0] = input.Components[1]
	if plan.Hash() != originalHash {
		t.Fatal("mutating constructor input changed the plan")
	}

	components := plan.Components()
	components[0] = components[1]
	if plan.Components()[0].Name() == plan.Components()[1].Name() {
		t.Fatal("mutating returned components changed the plan")
	}

	domainSelectors := plan.Components()[1].Selectors()
	domainSelectors[0] = mustSelector(t, "elsewhere")
	if plan.Components()[1].Selectors()[0].String() != "internal/{context}/domain" {
		t.Fatal("mutating returned selectors changed the plan")
	}

	contexts := plan.Contexts().Values()
	contexts[0] = mustContextName(t, "billing")
	if plan.Contexts().Values()[0].String() != "accounts" {
		t.Fatal("mutating returned contexts changed the plan")
	}
	if plan.Hash() != originalHash {
		t.Fatal("read access changed the policy hash")
	}
}

func TestNewPolicyPlanRejectsInvalidSemantics(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*policy.PolicyPlanInput)
	}{
		{
			name: "duplicate component",
			mutate: func(input *policy.PolicyPlanInput) {
				input.Components = append(input.Components, input.Components[0])
			},
		},
		{
			name: "rule from missing component",
			mutate: func(input *policy.PolicyPlanInput) {
				input.Rules[0] = mustRule(t, mustRuleID(t, "domain-is-pure"),
					mustComponentName(t, "missing"), 20, input.Rules[0].Kind(), input.Rules[0].Allow())
			},
		},
		{
			name: "top priority tie",
			mutate: func(input *policy.PolicyPlanInput) {
				input.Rules = append(input.Rules, mustRule(t, mustRuleID(t, "domain-duplicate"),
					mustComponentName(t, "domain"), 20, input.Rules[0].Kind(), input.Rules[0].Allow()))
			},
		},
		{
			name: "capability target missing",
			mutate: func(input *policy.PolicyPlanInput) {
				input.Capabilities[0] = mustCapability(t,
					mustCapabilityName(t, "shared-utilities"), mustComponentName(t, "missing"),
					"example.com/service/pkg/shared", []string{"IsAlphaNumeric"},
					"Deterministic value transformations.", "platform-team", "ARCH-123")
			},
		},
		{
			name: "exception source missing",
			mutate: func(input *policy.PolicyPlanInput) {
				input.Exceptions[0] = mustException(t,
					mustExceptionID(t, "legacy-import"), mustComponentName(t, "missing"),
					mustDependencyRef(t, "example.com/legacy"), "2027-01-31")
			},
		},
		{
			name: "duplicate exact import",
			mutate: func(input *policy.PolicyPlanInput) {
				exact, err := policy.NewExactImportComponent(mustComponentName(t, "other-import"),
					mustDependencyRef(t, "example.com/library"))
				if err != nil {
					t.Fatalf("NewExactImportComponent: %v", err)
				}
				duplicate, err := policy.NewExactImportComponent(mustComponentName(t, "duplicate-import"),
					mustDependencyRef(t, "example.com/library"))
				if err != nil {
					t.Fatalf("NewExactImportComponent: %v", err)
				}
				input.Components = append(input.Components, exact, duplicate)
			},
		},
		{
			name: "authoritative contexts without capture",
			mutate: func(input *policy.PolicyPlanInput) {
				app := input.Components[0].Name()
				domain := input.Components[1].Name()
				infra := input.Components[2].Name()
				appComponent, err := policy.NewPathComponent(app, []policy.Selector{mustSelector(t, "internal/app/**")})
				if err != nil {
					t.Fatalf("NewPathComponent: %v", err)
				}
				domainComponent, err := policy.NewPathComponent(domain, []policy.Selector{mustSelector(t, "internal/domain/**")})
				if err != nil {
					t.Fatalf("NewPathComponent: %v", err)
				}
				infraComponent, err := policy.NewPathComponent(infra, []policy.Selector{mustSelector(t, "internal/infrastructure/**")})
				if err != nil {
					t.Fatalf("NewPathComponent: %v", err)
				}
				sharedComponent, err := policy.NewPathComponent(mustComponentName(t, "shared"),
					[]policy.Selector{mustSelector(t, "pkg/shared/**")})
				if err != nil {
					t.Fatalf("NewPathComponent: %v", err)
				}
				input.Components = []policy.Component{appComponent, domainComponent, infraComponent, sharedComponent}
			},
		},
		{
			name: "capability shadowed by broad allow",
			mutate: func(input *policy.PolicyPlanInput) {
				app := input.Components[0].Name()
				domain := input.Components[1].Name()
				shared := mustComponentName(t, "shared")
				input.Rules[1] = mustRule(t, mustRuleID(t, "application-depends-inward"), app, 10, policy.RuleKindStandard,
					mustAllow(t, []policy.TargetRef{
						policy.NewComponentTargetRef(domain),
						policy.NewComponentTargetRef(shared),
					}, []policy.CapabilityName{mustCapabilityName(t, "shared-utilities")}, nil))
			},
		},
		{
			name: "capability shadowed by wildcard",
			mutate: func(input *policy.PolicyPlanInput) {
				app := input.Components[0].Name()
				input.Rules[1] = mustRule(t, mustRuleID(t, "application-depends-inward"), app, 10,
					policy.RuleKindComposition,
					mustAllow(t, []policy.TargetRef{policy.NewAllFirstPartyTargetRef()},
						[]policy.CapabilityName{mustCapabilityName(t, "shared-utilities")}, nil))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := basePlanInput(t)
			tt.mutate(&input)
			if _, err := policy.NewPolicyPlan(input); err == nil {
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
		kind, err := policy.ParseRuleKind(value)
		if err != nil {
			t.Fatalf("ParseRuleKind(%q): %v", value, err)
		}
		if kind.String() != value {
			t.Fatalf("ParseRuleKind(%q).String() = %q", value, kind)
		}
	}
	if _, err := policy.ParseRuleKind(""); err == nil {
		t.Fatal("empty rule kind succeeded")
	}
	if _, err := policy.ParseRuleKind("compose"); err == nil {
		t.Fatal("unknown rule kind succeeded")
	}
}

func TestWildcardTargetRequiresCompositionOrTechnicalRule(t *testing.T) {
	allowed := []policy.RuleKind{policy.RuleKindComposition, policy.RuleKindTechnical}
	t.Run(string(policy.RuleKindStandard), func(t *testing.T) {
		if _, err := policy.NewPolicyPlan(wildcardPlanInput(t, policy.RuleKindStandard)); err == nil {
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
	plan := mustPlan(t, wildcardPlanInput(t, policy.RuleKindComposition))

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

func TestContextsAndLimitsRejectInvalidValues(t *testing.T) {
	if _, err := policy.DeclareContexts(nil); err == nil {
		t.Fatal("empty declared contexts succeeded")
	}
	duplicate := mustContextName(t, "accounts")
	if _, err := policy.DeclareContexts([]policy.ContextName{duplicate, duplicate}); err == nil {
		t.Fatal("duplicate declared contexts succeeded")
	}
	if _, err := policy.NewLimits(0); err == nil {
		t.Fatal("zero findings limit succeeded")
	}
}
