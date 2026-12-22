package policy_test

import (
	"strings"
	"testing"

	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func TestPolicyHashKnownAnswer(t *testing.T) {
	component, err := domainpolicy.NewPathComponent(mustComponentName(t, "application"),
		[]domainpolicy.Selector{mustSelector(t, "internal/**")})
	if err != nil {
		t.Fatalf("NewPathComponent: %v", err)
	}
	limits, err := domainpolicy.NewLimits(100)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	plan := mustPlan(t, domainpolicy.PolicyPlanInput{
		Components: []domainpolicy.Component{component},
		Limits:     limits,
	})
	const want = "887ebe56e0f74b349a3cfdb76c9ecc464fde8dd3f95987a3745ef94d5d07a2cd"
	if got := plan.Hash().String(); got != want {
		t.Fatalf("policy hash = %s, want %s", got, want)
	}
}

func TestPolicyHashKnownAnswerWithRule(t *testing.T) {
	plan := mustPlan(t, basePlanInput(t))
	const want = "1dcb53b05b020fa91323c6925d51da6dd03818450b09caa8675f97f46eedc318"
	if got := plan.Hash().String(); got != want {
		t.Fatalf("policy hash = %s, want %s", got, want)
	}
}

func TestPolicyHashRepresentsRootSelectorExplicitly(t *testing.T) {
	limits, err := domainpolicy.NewLimits(100)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	rootComponent, err := domainpolicy.NewPathComponent(mustComponentName(t, "root"),
		[]domainpolicy.Selector{mustSelector(t, ".")})
	if err != nil {
		t.Fatalf("NewPathComponent(root): %v", err)
	}
	globstarComponent, err := domainpolicy.NewPathComponent(mustComponentName(t, "root"),
		[]domainpolicy.Selector{mustSelector(t, "**")})
	if err != nil {
		t.Fatalf("NewPathComponent(globstar): %v", err)
	}
	rootPlan := mustPlan(t, domainpolicy.PolicyPlanInput{
		Components: []domainpolicy.Component{rootComponent},
		Limits:     limits,
	})
	globstarPlan := mustPlan(t, domainpolicy.PolicyPlanInput{
		Components: []domainpolicy.Component{globstarComponent},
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

	shared := mustComponentName(t, "shared")
	capabilityName := mustCapabilityName(t, "shared-utilities")
	app := mustComponentName(t, "application")

	mutations := map[string]func(*domainpolicy.PolicyPlanInput){
		"capability reason": func(input *domainpolicy.PolicyPlanInput) {
			input.Capabilities[0] = mustCapability(t, capabilityName, shared,
				"example.com/service/pkg/shared", []string{"IsAlphaNumeric", "MillisToTime"},
				"Changed reason.", "platform-team", "ARCH-123")
		},
		"capability owner": func(input *domainpolicy.PolicyPlanInput) {
			input.Capabilities[0] = mustCapability(t, capabilityName, shared,
				"example.com/service/pkg/shared", []string{"IsAlphaNumeric", "MillisToTime"},
				"Deterministic value transformations.", "other-team", "ARCH-123")
		},
		"capability reference": func(input *domainpolicy.PolicyPlanInput) {
			input.Capabilities[0] = mustCapability(t, capabilityName, shared,
				"example.com/service/pkg/shared", []string{"IsAlphaNumeric", "MillisToTime"},
				"Deterministic value transformations.", "platform-team", "ARCH-456")
		},
		"capability functions": func(input *domainpolicy.PolicyPlanInput) {
			input.Capabilities[0] = mustCapability(t, capabilityName, shared,
				"example.com/service/pkg/shared", []string{"IsAlphaNumeric"},
				"Deterministic value transformations.", "platform-team", "ARCH-123")
		},
		"exception expiry": func(input *domainpolicy.PolicyPlanInput) {
			input.Exceptions[0] = mustException(t, mustExceptionID(t, "legacy-import"), app,
				mustDependencyRef(t, "example.com/legacy"), "2027-02-01")
		},
		"contexts": func(input *domainpolicy.PolicyPlanInput) {
			contexts, err := domainpolicy.DeclareContexts([]domainpolicy.ContextName{
				mustContextName(t, "accounts"),
				mustContextName(t, "billing"),
			})
			if err != nil {
				t.Fatalf("DeclareContexts: %v", err)
			}
			input.Contexts = contexts
		},
		"max findings": func(input *domainpolicy.PolicyPlanInput) {
			limits, err := domainpolicy.NewLimits(101)
			if err != nil {
				t.Fatalf("NewLimits: %v", err)
			}
			input.Limits = limits
		},
		"rule kind": func(input *domainpolicy.PolicyPlanInput) {
			input.Rules[0] = mustRule(t, input.Rules[0].ID(), input.Rules[0].From(),
				domainpolicy.RuleKindComposition, input.Rules[0].Allow())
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
