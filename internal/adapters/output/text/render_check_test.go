package textoutput_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	adaptertextoutput "github.com/soulcodex/valado/internal/adapters/output/text"
	applicationcheck "github.com/soulcodex/valado/internal/application/check"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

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
	result, err := applicationcheck.NewResult(applicationcheck.ResultInput{
		State:      domainanalysis.StateViolation,
		PolicyHash: hash,
		Config:     mustLogicalPath(t, "valado.yaml"),
		Summary:    summary,
		Findings:   []applicationcheck.Finding{applicationcheck.NewFinding(domainFinding)},
	})
	if err != nil {
		t.Fatalf("check.NewResult: %v", err)
	}
	var output bytes.Buffer
	if err := (adaptertextoutput.Renderer{}).RenderCheck(&output, result); err != nil {
		t.Fatalf("RenderCheck: %v", err)
	}
	if !strings.Contains(output.String(), "- violation undeclared-context: the observed context is not declared\n") ||
		!strings.Contains(output.String(), "  context: Other\n") {
		t.Fatalf("text output = %s", output.String())
	}
}

func semanticCheckResult(t *testing.T) applicationcheck.Result {
	t.Helper()
	identity, err := domainanalysis.NewAdapterIdentity("go", "v1")
	if err != nil {
		t.Fatalf("NewAdapterIdentity: %v", err)
	}
	sourceUnit := mustLogicalPath(t, "internal/app/service")
	sourceComponent, err := domainpolicy.NewComponentName("app")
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
	ruleID, err := domainpolicy.NewRuleID("app-deps")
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
	result, err := applicationcheck.NewResult(applicationcheck.ResultInput{
		State:      domainanalysis.StateViolation,
		PolicyHash: hash,
		Config:     mustLogicalPath(t, "valado.yaml"),
		Summary:    summary,
		Findings:   []applicationcheck.Finding{applicationcheck.NewFinding(domainFinding)},
	})
	if err != nil {
		t.Fatalf("check.NewResult: %v", err)
	}
	return result
}

func TestRenderCheckText(t *testing.T) {
	result := semanticCheckResult(t)
	var output bytes.Buffer
	if err := (adaptertextoutput.Renderer{}).RenderCheck(&output, result); err != nil {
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
	location, err := applicationcheck.NewLocation(mustLogicalPath(t, "policy/valado.yaml"), 4, 12)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	finding, err := applicationcheck.NewBaselineFinding(applicationcheck.BaselineFindingInput{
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
	result, err := applicationcheck.NewBaselineResult(applicationcheck.ResultInput{
		State:    domainanalysis.StateInvalidPolicy,
		Config:   mustLogicalPath(t, "policy/valado.yaml"),
		Summary:  summary,
		Findings: []applicationcheck.Finding{finding},
	})
	if err != nil {
		t.Fatalf("NewBaselineResult: %v", err)
	}
	var output bytes.Buffer
	if err := (adaptertextoutput.Renderer{}).RenderCheck(&output, result); err != nil {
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
