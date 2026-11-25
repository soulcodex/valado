package textoutput_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	textoutput "github.com/soulcodex/valado/internal/adapters/output/text"
	"github.com/soulcodex/valado/internal/application/check"
	"github.com/soulcodex/valado/internal/application/configcheck"
	"github.com/soulcodex/valado/internal/application/policydiff"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

func testPolicyHash(t *testing.T) policy.PolicyHash {
	t.Helper()
	limits, err := policy.NewLimits(10)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	plan, err := policy.NewPolicyPlan(policy.PolicyPlanInput{Limits: limits})
	if err != nil {
		t.Fatalf("NewPolicyPlan: %v", err)
	}
	return plan.Hash()
}

func mustLogicalPath(t *testing.T, value string) policy.LogicalPath {
	t.Helper()
	logical, err := policy.NewLogicalPath(value)
	if err != nil {
		t.Fatalf("NewLogicalPath(%q): %v", value, err)
	}
	return logical
}

func mustCode(t *testing.T, value string) domainanalysis.Code {
	t.Helper()
	code, err := domainanalysis.NewCode(value)
	if err != nil {
		t.Fatalf("NewCode(%q): %v", value, err)
	}
	return code
}

func mustMessage(t *testing.T, value string) domainanalysis.Message {
	t.Helper()
	message, err := domainanalysis.NewMessage(value)
	if err != nil {
		t.Fatalf("NewMessage(%q): %v", value, err)
	}
	return message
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

func mustContextValue(t *testing.T, value string) policy.ContextValue {
	t.Helper()
	context, err := policy.NewContextValue(value)
	if err != nil {
		t.Fatalf("NewContextValue(%q): %v", value, err)
	}
	return context
}

func mustContextName(t *testing.T, value string) policy.ContextName {
	t.Helper()
	name, err := policy.NewContextName(value)
	if err != nil {
		t.Fatalf("NewContextName(%q): %v", value, err)
	}
	return name
}

func TestRenderPassFromTypedResult(t *testing.T) {
	summary, err := domainanalysis.NewResultSummary(domainanalysis.ResultCounts{
		Units: 2,
		Edges: 3,
	}, false)
	if err != nil {
		t.Fatalf("NewResultSummary: %v", err)
	}
	result, err := configcheck.NewResult(configcheck.ResultInput{
		State:      domainanalysis.StatePass,
		PolicyHash: testPolicyHash(t),
		Config:     mustLogicalPath(t, "policy/valado.yaml"),
		Summary:    summary,
		Findings:   []configcheck.Finding{},
	})
	if err != nil {
		t.Fatalf("NewResult: %v", err)
	}
	hash, ok := result.PolicyHash()
	if !ok {
		t.Fatal("pass result has no policy hash")
	}
	var output bytes.Buffer
	if err := (textoutput.Renderer{}).Render(&output, result); err != nil {
		t.Fatalf("Render: %v", err)
	}
	want := fmt.Sprintf(`config check: pass
config: policy/valado.yaml
policy: %s
summary: units=2 edges=3 violations=0 incomplete=0 invalid-policy=0 truncated=false
findings: none
`, hash.String())
	if output.String() != want {
		t.Fatalf("text output =\n%s\nwant\n%s", output.String(), want)
	}
}

func TestRenderConfigCheckReportTextIsSortedAndSafe(t *testing.T) {
	selectedRule := mustRuleID(t, "app-deps")
	report := &configcheck.Report{
		Components: []configcheck.ComponentReport{{
			Name:         mustComponentName(t, "app"),
			Kind:         configcheck.ComponentKindPaths,
			SourceUnits:  1,
			TargetUnits:  1,
			SelectedRule: &selectedRule,
		}},
		Overlaps: configcheck.OverlapReport{
			Count: 1,
			Units: []configcheck.OverlapUnit{{
				Unit: mustLogicalPath(t, "internal/app"),
				Components: []policy.ComponentName{
					mustComponentName(t, "app"),
					mustComponentName(t, "infra"),
				},
			}},
		},
		Contexts: configcheck.ContextReport{
			Mode:            configcheck.ContextModeDeclared,
			InferredCount:   0,
			Inferred:        []policy.ContextValue{},
			DeclaredCount:   2,
			Declared:        []policy.ContextName{mustContextName(t, "accounts"), mustContextName(t, "identity")},
			ObservedCount:   1,
			Observed:        []policy.ContextValue{mustContextValue(t, "accounts")},
			DormantCount:    1,
			Dormant:         []policy.ContextName{mustContextName(t, "identity")},
			UndeclaredCount: 0,
			Undeclared:      []policy.ContextValue{},
		},
		Coverage: configcheck.CoverageReport{
			UnclassifiedSourceUnits: configcheck.UnitList{
				Count: 1,
				Units: []policy.LogicalPath{mustLogicalPath(t, "internal/other")},
			},
			UnclassifiedTargetUnits: configcheck.UnitList{Count: 0, Units: []policy.LogicalPath{}},
			TiedSourceUnits:         configcheck.UnitList{Count: 0, Units: []policy.LogicalPath{}},
		},
	}
	summary, err := domainanalysis.NewResultSummary(domainanalysis.ResultCounts{Units: 1, Edges: 1}, false)
	if err != nil {
		t.Fatalf("NewResultSummary: %v", err)
	}
	result, err := configcheck.NewResult(configcheck.ResultInput{
		State:      domainanalysis.StatePass,
		PolicyHash: testPolicyHash(t),
		Config:     mustLogicalPath(t, "valado.yaml"),
		Summary:    summary,
		Findings:   []configcheck.Finding{},
		Report:     report,
	})
	if err != nil {
		t.Fatalf("NewResult: %v", err)
	}
	var output bytes.Buffer
	if err := (textoutput.Renderer{}).Render(&output, result); err != nil {
		t.Fatalf("Render: %v", err)
	}
	want := `report:
  components:
  - app kind=paths source-units=1 target-units=1 import-matches=0 selected-rule=app-deps
  overlaps: count=1
  - internal/app components=[app,infra]
  contexts: mode=declared inferred-count=0 inferred=[] declared-count=2 declared=[accounts,identity] observed-count=1 observed=[accounts] dormant-count=1 dormant=[identity] undeclared-count=0 undeclared=[]
  coverage:
    unclassified-source-units: count=1 units=[internal/other]
    unclassified-target-units: count=0 units=[]
    tied-source-units: count=0 units=[]
`
	if !strings.Contains(output.String(), want) {
		t.Fatalf("text output =\n%s\nwant report section\n%s", output.String(), want)
	}
	if strings.Contains(output.String(), "/Users/") || strings.Contains(output.String(), "dependency") {
		t.Fatalf("text report exposed unsafe evidence: %s", output.String())
	}
}

func TestRenderCheckUndeclaredContextText(t *testing.T) {
	identity, err := domainanalysis.NewAdapterIdentity("go", "v1")
	if err != nil {
		t.Fatalf("NewAdapterIdentity: %v", err)
	}
	context := mustContextValue(t, "Other")
	subject := domainanalysis.NewSubject(domainanalysis.SubjectInput{Context: &context})
	message := mustMessage(t, "the observed context is not declared")
	hash := testPolicyHash(t)
	domainFinding, err := domainanalysis.NewFinding(domainanalysis.FindingInput{
		Adapter:    identity,
		PolicyHash: hash,
		State:      domainanalysis.StateViolation,
		Code:       mustCode(t, "undeclared-context"),
		Subject:    subject,
		Message:    &message,
	})
	if err != nil {
		t.Fatalf("NewFinding: %v", err)
	}
	summary, err := domainanalysis.NewResultSummary(domainanalysis.ResultCounts{
		Units:      1,
		Violations: 1,
	}, false)
	if err != nil {
		t.Fatalf("NewResultSummary: %v", err)
	}
	result, err := check.NewResult(check.ResultInput{
		State:      domainanalysis.StateViolation,
		PolicyHash: hash,
		Config:     mustLogicalPath(t, "valado.yaml"),
		Summary:    summary,
		Findings:   []check.Finding{check.NewFinding(domainFinding)},
	})
	if err != nil {
		t.Fatalf("check.NewResult: %v", err)
	}
	var output bytes.Buffer
	if err := (textoutput.Renderer{}).RenderCheck(&output, result); err != nil {
		t.Fatalf("RenderCheck: %v", err)
	}
	if !strings.Contains(output.String(), "- violation undeclared-context: the observed context is not declared\n") ||
		!strings.Contains(output.String(), "  context: Other\n") {
		t.Fatalf("text output = %s", output.String())
	}
}

func TestRenderInvalidPolicyFindingWithSafeLocation(t *testing.T) {
	location, err := configcheck.NewLocation(mustLogicalPath(t, "policy/valado.yaml"), 4, 12)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	finding, err := configcheck.NewFinding(configcheck.FindingInput{
		State:    domainanalysis.StateInvalidPolicy,
		Code:     mustCode(t, "invalid-selector"),
		Message:  mustMessage(t, "a policy selector is invalid"),
		Location: &location,
	})
	if err != nil {
		t.Fatalf("NewFinding: %v", err)
	}
	summary, err := domainanalysis.NewResultSummary(domainanalysis.ResultCounts{InvalidPolicy: 1}, false)
	if err != nil {
		t.Fatalf("NewResultSummary: %v", err)
	}
	result, err := configcheck.NewResult(configcheck.ResultInput{
		State:    domainanalysis.StateInvalidPolicy,
		Config:   mustLogicalPath(t, "policy/valado.yaml"),
		Summary:  summary,
		Findings: []configcheck.Finding{finding},
	})
	if err != nil {
		t.Fatalf("NewResult: %v", err)
	}
	var output bytes.Buffer
	if err := (textoutput.Renderer{}).Render(&output, result); err != nil {
		t.Fatalf("Render: %v", err)
	}
	want := `config check: invalid-policy
config: policy/valado.yaml
summary: units=0 edges=0 violations=0 incomplete=0 invalid-policy=1 truncated=false
findings:
- invalid-policy invalid-selector: a policy selector is invalid
  at policy/valado.yaml:4:12
`
	if output.String() != want {
		t.Fatalf("text output =\n%s\nwant\n%s", output.String(), want)
	}
	if strings.Contains(output.String(), "absolute") {
		t.Fatalf("text output leaked selector text: %s", output.String())
	}
}

func semanticCheckResult(t *testing.T) check.Result {
	t.Helper()
	identity, err := domainanalysis.NewAdapterIdentity("go", "v1")
	if err != nil {
		t.Fatalf("NewAdapterIdentity: %v", err)
	}
	sourceUnit := mustLogicalPath(t, "internal/app/service")
	sourceComponent, err := policy.NewComponentName("app")
	if err != nil {
		t.Fatalf("NewComponentName: %v", err)
	}
	dependencyID, err := domainanalysis.NewDependencyID("example.com/module/internal/domain")
	if err != nil {
		t.Fatalf("NewDependencyID: %v", err)
	}
	dependency, err := domainanalysis.NewDependency(dependencyID, domainanalysis.DependencyProject)
	if err != nil {
		t.Fatalf("NewDependency: %v", err)
	}
	ruleID, err := policy.NewRuleID("app-deps")
	if err != nil {
		t.Fatalf("NewRuleID: %v", err)
	}
	subject := domainanalysis.NewSubject(domainanalysis.SubjectInput{
		SourceUnit:      &sourceUnit,
		SourceComponent: &sourceComponent,
		Dependency:      &dependency,
		Rule:            &ruleID,
	})
	location, err := domainanalysis.NewLocation(mustLogicalPath(t, "internal/app/service.go"), 7)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	message := mustMessage(t, "the dependency is not allowed")
	hash := testPolicyHash(t)
	domainFinding, err := domainanalysis.NewFinding(domainanalysis.FindingInput{
		Adapter:    identity,
		PolicyHash: hash,
		State:      domainanalysis.StateViolation,
		Code:       mustCode(t, "dependency-not-allowed"),
		Subject:    subject,
		Location:   &location,
		Message:    &message,
	})
	if err != nil {
		t.Fatalf("NewFinding: %v", err)
	}
	summary, err := domainanalysis.NewResultSummary(domainanalysis.ResultCounts{
		Units:      1,
		Edges:      1,
		Violations: 1,
	}, false)
	if err != nil {
		t.Fatalf("NewResultSummary: %v", err)
	}
	result, err := check.NewResult(check.ResultInput{
		State:      domainanalysis.StateViolation,
		PolicyHash: hash,
		Config:     mustLogicalPath(t, "valado.yaml"),
		Summary:    summary,
		Findings:   []check.Finding{check.NewFinding(domainFinding)},
	})
	if err != nil {
		t.Fatalf("check.NewResult: %v", err)
	}
	return result
}

func TestRenderCheckText(t *testing.T) {
	result := semanticCheckResult(t)
	var output bytes.Buffer
	if err := (textoutput.Renderer{}).RenderCheck(&output, result); err != nil {
		t.Fatalf("RenderCheck: %v", err)
	}
	hash, _ := result.PolicyHash()
	id, _ := result.Findings()[0].ID()
	want := fmt.Sprintf(`check: violation
config: valado.yaml
policy: %s
summary: units=1 edges=1 violations=1 incomplete=0 invalid-policy=0 truncated=false
findings:
- violation dependency-not-allowed: the dependency is not allowed
  id: %s
  source: internal/app/service (app)
  dependency: example.com/module/internal/domain (project)
  rule: app-deps
  at internal/app/service.go:7
`, hash, id)
	if output.String() != want {
		t.Fatalf("text output =\n%s\nwant\n%s", output.String(), want)
	}
}

func TestRenderCheckBaselineText(t *testing.T) {
	location, err := check.NewLocation(mustLogicalPath(t, "policy/valado.yaml"), 4, 12)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	finding, err := check.NewBaselineFinding(check.BaselineFindingInput{
		State:    domainanalysis.StateInvalidPolicy,
		Code:     "invalid-selector",
		Message:  "a policy selector is invalid",
		Location: &location,
	})
	if err != nil {
		t.Fatalf("NewBaselineFinding: %v", err)
	}
	summary, err := domainanalysis.NewResultSummary(domainanalysis.ResultCounts{InvalidPolicy: 1}, false)
	if err != nil {
		t.Fatalf("NewResultSummary: %v", err)
	}
	result, err := check.NewBaselineResult(check.ResultInput{
		State:    domainanalysis.StateInvalidPolicy,
		Config:   mustLogicalPath(t, "policy/valado.yaml"),
		Summary:  summary,
		Findings: []check.Finding{finding},
	})
	if err != nil {
		t.Fatalf("NewBaselineResult: %v", err)
	}
	var output bytes.Buffer
	if err := (textoutput.Renderer{}).RenderCheck(&output, result); err != nil {
		t.Fatalf("RenderCheck: %v", err)
	}
	want := `check: invalid-policy
config: policy/valado.yaml
summary: units=0 edges=0 violations=0 incomplete=0 invalid-policy=1 truncated=false
findings:
- invalid-policy invalid-selector: a policy selector is invalid
  at policy/valado.yaml:4:12
`
	if output.String() != want {
		t.Fatalf("text output =\n%s\nwant\n%s", output.String(), want)
	}
}

func TestRenderPolicyDiffFromTypedResult(t *testing.T) {
	equivalent := false
	result, err := policydiff.NewResult(policydiff.ResultInput{
		State:         domainanalysis.StatePass,
		BaseHash:      testPolicyHash(t),
		CandidateHash: testPolicyHash(t),
		Equivalent:    &equivalent,
		ChangeCount:   3,
		Changes: []policydiff.Change{{
			Action:   policydiff.ActionChanged,
			Entity:   policydiff.EntityLimits,
			Identity: "limits",
			Before:   &policydiff.Fragment{Limits: &policydiff.LimitsFragment{MaxFindings: 10}},
			After:    &policydiff.Fragment{Limits: &policydiff.LimitsFragment{MaxFindings: 11}},
		}, {
			Action:   policydiff.ActionChanged,
			Entity:   policydiff.EntityContexts,
			Identity: "contexts",
			Before:   &policydiff.Fragment{Contexts: &policydiff.ContextsFragment{Mode: "inferred", Values: []string{}}},
			After:    &policydiff.Fragment{Contexts: &policydiff.ContextsFragment{Mode: "declared", Values: []string{"accounts"}}},
		}},
	})
	if err != nil {
		t.Fatalf("NewResult: %v", err)
	}
	var output bytes.Buffer
	if err := (textoutput.Renderer{}).RenderDiff(&output, result); err != nil {
		t.Fatalf("RenderDiff: %v", err)
	}
	want := "policy diff: pass\n" +
		"equivalent: false\n" +
		fmt.Sprintf("base: %s\n", testPolicyHash(t)) +
		fmt.Sprintf("candidate: %s\n", testPolicyHash(t)) +
		"summary: changes=3 truncated=true\n" +
		"changes:\n" +
		"- changed limits limits\n" +
		"  before: limits max-findings=10\n" +
		"  after: limits max-findings=11\n" +
		"- changed contexts contexts\n" +
		"  before: contexts mode=inferred values=[]\n" +
		"  after: contexts mode=declared values=[accounts]\n" +
		"findings: none\n"
	if output.String() != want {
		t.Fatalf("text output =\n%s\nwant\n%s", output.String(), want)
	}
}

func TestRenderPolicyDiffNonPassFromTypedResult(t *testing.T) {
	result, err := policydiff.NewResult(policydiff.ResultInput{
		State: domainanalysis.StateIncomplete,
		Findings: []policydiff.Finding{{
			Side:    policydiff.SideCandidate,
			State:   domainanalysis.StateIncomplete,
			Code:    mustCode(t, "root-module-missing"),
			Message: mustMessage(t, "the root module is unavailable"),
			Location: &policydiff.Location{
				Path: mustLogicalPath(t, "valado.yaml"),
				Line: 1,
			},
		}},
	})
	if err != nil {
		t.Fatalf("NewResult: %v", err)
	}
	var output bytes.Buffer
	if err := (textoutput.Renderer{}).RenderDiff(&output, result); err != nil {
		t.Fatalf("RenderDiff: %v", err)
	}
	want := "policy diff: incomplete\n" +
		"summary: changes=0 truncated=false\n" +
		"changes: none\n" +
		"findings:\n" +
		"- candidate incomplete root-module-missing: the root module is unavailable\n" +
		"  at valado.yaml:1\n"
	if output.String() != want {
		t.Fatalf("text output =\n%s\nwant\n%s", output.String(), want)
	}
}
