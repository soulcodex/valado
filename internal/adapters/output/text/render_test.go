package textoutput_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	textoutput "github.com/soulcodex/valado/internal/adapters/output/text"
	"github.com/soulcodex/valado/internal/application/configcheck"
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
