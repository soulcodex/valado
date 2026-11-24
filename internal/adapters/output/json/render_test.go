package jsonoutput_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	jsonoutput "github.com/soulcodex/valado/internal/adapters/output/json"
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

func passResult(t *testing.T) configcheck.Result {
	t.Helper()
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
	return result
}

func TestRenderPassUsesCanonicalJSON(t *testing.T) {
	result := passResult(t)
	hash, ok := result.PolicyHash()
	if !ok {
		t.Fatal("pass result has no policy hash")
	}
	var output bytes.Buffer
	if err := (jsonoutput.Renderer{}).Render(&output, result); err != nil {
		t.Fatalf("Render: %v", err)
	}
	want := fmt.Sprintf(
		"{\"apiVersion\":\"valado.soulcodex.link/v1alpha1\",\"config\":{\"path\":\"policy/valado.yaml\"},\"findings\":[],\"kind\":\"ConfigCheckResult\",\"policyHash\":%q,\"result\":\"pass\",\"summary\":{\"edges\":3,\"incomplete\":0,\"invalidPolicy\":0,\"truncated\":false,\"units\":2,\"violations\":0}}\n",
		hash.String(),
	)
	if output.String() != want {
		t.Fatalf("JSON output =\n%s\nwant\n%s", output.String(), want)
	}
	for _, forbidden := range []string{"sourceUnit", "dependency", "accepted"} {
		if strings.Contains(output.String(), forbidden) {
			t.Fatalf("pass JSON contains accepted-edge field %q", forbidden)
		}
	}
}

func TestRenderOmitsUnavailablePolicyAndConfig(t *testing.T) {
	summary, err := domainanalysis.NewResultSummary(domainanalysis.ResultCounts{Incomplete: 1}, false)
	if err != nil {
		t.Fatalf("NewResultSummary: %v", err)
	}
	finding, err := configcheck.NewFinding(configcheck.FindingInput{
		State:   domainanalysis.StateIncomplete,
		Code:    mustCode(t, "root-missing"),
		Message: mustMessage(t, "the repository root does not exist"),
	})
	if err != nil {
		t.Fatalf("NewFinding: %v", err)
	}
	result, err := configcheck.NewResult(configcheck.ResultInput{
		State:    domainanalysis.StateIncomplete,
		Summary:  summary,
		Findings: []configcheck.Finding{finding},
	})
	if err != nil {
		t.Fatalf("NewResult: %v", err)
	}
	var output bytes.Buffer
	if err := (jsonoutput.Renderer{}).Render(&output, result); err != nil {
		t.Fatalf("Render: %v", err)
	}
	if strings.Contains(output.String(), "policyHash") {
		t.Fatalf("JSON exposed an unavailable policy hash: %s", output.String())
	}
	if strings.Contains(output.String(), "\"config\"") {
		t.Fatalf("JSON exposed unavailable config provenance: %s", output.String())
	}
	if !strings.Contains(output.String(), "\"findings\":[") {
		t.Fatalf("JSON findings is not an array: %s", output.String())
	}
}

func TestRenderFindingUsesSafeLogicalLocationAndNoID(t *testing.T) {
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
	if err := (jsonoutput.Renderer{}).Render(&output, result); err != nil {
		t.Fatalf("Render: %v", err)
	}
	wantFinding := `{"code":"invalid-selector","location":{"column":12,"line":4,"path":"policy/valado.yaml"},"message":"a policy selector is invalid","state":"invalid-policy"}`
	if !strings.Contains(output.String(), wantFinding) {
		t.Fatalf("finding JSON = %s, want %s", output.String(), wantFinding)
	}
	if strings.Contains(output.String(), "\"id\"") {
		t.Fatalf("baseline finding exposed an id: %s", output.String())
	}
}

func TestRenderIsDeterministic(t *testing.T) {
	result := passResult(t)
	var first bytes.Buffer
	var second bytes.Buffer
	if err := (jsonoutput.Renderer{}).Render(&first, result); err != nil {
		t.Fatalf("first Render: %v", err)
	}
	if err := (jsonoutput.Renderer{}).Render(&second, result); err != nil {
		t.Fatalf("second Render: %v", err)
	}
	if first.String() != second.String() {
		t.Fatalf("JSON rendering is not deterministic:\n%s\n%s", first.String(), second.String())
	}
}
