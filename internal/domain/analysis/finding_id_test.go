package analysis_test

import (
	"strings"
	"testing"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func TestFindingIDIgnoresLocationAndMessage(t *testing.T) {
	firstInput := baseFindingInput(t)
	secondInput := baseFindingInput(t)
	secondLocation := mustLocation(t, "internal/app/other.go", 900)
	secondMessage := mustMessage(t, "a different human-readable explanation")
	secondInput.Location = &secondLocation
	secondInput.Message = &secondMessage

	first := mustFinding(t, firstInput)
	second := mustFinding(t, secondInput)
	if first.ID() != second.ID() {
		t.Fatalf("location or message changed finding ID: %s != %s", first.ID(), second.ID())
	}

	firstID := first.ID().String()
	if !strings.HasPrefix(firstID, "f1_") || len(firstID) != 67 {
		t.Fatalf("finding ID = %q, want f1_ plus 64 hex characters", firstID)
	}
	if strings.ToLower(firstID[3:]) != firstID[3:] {
		t.Fatalf("finding ID hex is not lowercase: %q", firstID)
	}
}

func TestFindingIDKnownAnswer(t *testing.T) {
	const want = "f1_46149c2792e74c3134147c17f77887809396e9e9382fa584dcf8bb97bf51e26a"
	if got := mustFinding(t, baseFindingInput(t)).ID().String(); got != want {
		t.Fatalf("finding ID = %s, want %s", got, want)
	}
}

func TestFindingIDKnownAnswerWithRulePolicy(t *testing.T) {
	plan := mustPlan(t,
		[]domainpolicy.Component{mustPathComponent(t, "application", "internal/**")},
		[]domainpolicy.Rule{mustRule(t, "application-deps", "application", domainpolicy.RuleKindStandard, nil, nil)},
		nil,
	)
	input := baseFindingInput(t)
	input.PolicyHash = plan.Hash()
	const want = "f1_1e76bc79f38ff6ee2767b308886e1df7133c8504960703132faae1d6277cb1df"
	if got := mustFinding(t, input).ID().String(); got != want {
		t.Fatalf("finding ID = %s, want %s", got, want)
	}
}

func TestFindingIDChangesForFingerprintFields(t *testing.T) {
	base := mustFinding(t, baseFindingInput(t)).ID()

	mutations := map[string]func(*domainanalysis.FindingInput){
		"policy hash": func(input *domainanalysis.FindingInput) {
			input.PolicyHash = mustPolicyHash(t, 101)
		},
		"adapter id": func(input *domainanalysis.FindingInput) {
			input.Adapter = mustAdapter(t, "go-alt", "v1")
		},
		"adapter version": func(input *domainanalysis.FindingInput) {
			input.Adapter = mustAdapter(t, "go", "v2")
		},
		"source unit": func(input *domainanalysis.FindingInput) {
			sourceUnit := mustLogicalPath(t, "internal/app/other")
			input.Subject = domainanalysis.NewSubject(domainanalysis.SubjectInput{
				SourceUnit: &sourceUnit,
			})
		},
		"source component": func(input *domainanalysis.FindingInput) {
			sourceComponent := mustComponentName(t, "infrastructure")
			input.Subject = domainanalysis.NewSubject(domainanalysis.SubjectInput{
				SourceComponent: &sourceComponent,
			})
		},
		"dependency": func(input *domainanalysis.FindingInput) {
			dependency := mustDependency(t, "example.com/other", domainanalysis.DependencyProject)
			input.Subject = domainanalysis.NewSubject(domainanalysis.SubjectInput{
				Dependency: &dependency,
			})
		},
		"dependency kind": func(input *domainanalysis.FindingInput) {
			dependency := mustDependency(t, "example.com/legacy", domainanalysis.DependencyExternal)
			input.Subject = domainanalysis.NewSubject(domainanalysis.SubjectInput{
				Dependency: &dependency,
			})
		},
		"selected rule": func(input *domainanalysis.FindingInput) {
			rule := mustRuleID(t, "infrastructure-dependencies")
			input.Subject = domainanalysis.NewSubject(domainanalysis.SubjectInput{
				Rule: &rule,
			})
		},
		"capability": func(input *domainanalysis.FindingInput) {
			capability := mustCapabilityName(t, "other-utilities")
			input.Subject = domainanalysis.NewSubject(domainanalysis.SubjectInput{
				Capability: &capability,
			})
		},
		"context": func(input *domainanalysis.FindingInput) {
			context := mustContextValue(t, "billing")
			input.Subject = domainanalysis.NewSubject(domainanalysis.SubjectInput{
				Context: &context,
			})
		},
		"state": func(input *domainanalysis.FindingInput) {
			input.State = domainanalysis.StateIncomplete
		},
		"code": func(input *domainanalysis.FindingInput) {
			input.Code = mustCode(t, "dependency-unresolved")
		},
	}

	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			input := baseFindingInput(t)
			mutate(&input)
			if id := mustFinding(t, input).ID(); id == base {
				t.Fatalf("change to %s preserved finding ID %s", name, base)
			}
		})
	}
}

func TestFindingIDParsing(t *testing.T) {
	id := mustFinding(t, baseFindingInput(t)).ID()
	parsed, err := domainanalysis.ParseFindingID(id.String())
	if err != nil {
		t.Fatalf("ParseFindingID: %v", err)
	}
	if parsed != id {
		t.Fatalf("parsed ID %s != %s", parsed, id)
	}

	invalid := []string{
		"",
		"f1_",
		"F1_" + strings.Repeat("a", 64),
		"x1_" + strings.Repeat("a", 64),
		"f1_" + strings.Repeat("A", 64),
		"f1_" + strings.Repeat("a", 63),
		"f1_" + strings.Repeat("a", 65),
		"f1_" + strings.Repeat("g", 64),
	}
	for _, value := range invalid {
		t.Run(value, func(t *testing.T) {
			if _, err := domainanalysis.ParseFindingID(value); err == nil {
				t.Fatalf("ParseFindingID(%q) succeeded", value)
			}
		})
	}
}

func TestFindingIDRootUnitIsStableAndDistinct(t *testing.T) {
	input := baseFindingInput(t)
	root := domainpolicy.NewRootLogicalPath()
	input.Subject = domainanalysis.NewSubject(domainanalysis.SubjectInput{SourceUnit: &root})
	input.Location = nil
	first := mustFinding(t, input)
	second := mustFinding(t, input)
	if first.ID() != second.ID() {
		t.Fatalf("root finding ID is unstable: %s != %s", first.ID(), second.ID())
	}
	if first.ID() == mustFinding(t, baseFindingInput(t)).ID() {
		t.Fatal("root source unit did not change the finding ID")
	}
}
