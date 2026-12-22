package jsonoutput_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/gowebpki/jcs"
	adapterjsonoutput "github.com/soulcodex/valado/internal/adapters/output/json"
	applicationcheck "github.com/soulcodex/valado/internal/application/check"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func TestRenderCheckFindingExposesObservedContext(t *testing.T) {
	identity, err := domainanalysis.NewAdapterIdentity("go", "v1")
	if err != nil {
		t.Fatalf("NewAdapterIdentity: %v", err)
	}
	context := mustContextValue(t, "Other")
	subject := domainanalysis.NewSubject(domainanalysis.SubjectInput{Context: &context})
	message := mustMessage(t, "the observed context is not declared")
	hash := checkPolicyHash(t)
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
	result, err := applicationcheck.NewResult(applicationcheck.ResultInput{
		State:      domainanalysis.StateViolation,
		PolicyHash: hash,
		Config:     mustLogicalPath(t, "valado.yaml"),
		Summary: mustCheckSummary(t, domainanalysis.ResultCounts{
			Units:      1,
			Violations: 1,
		}, false),
		Findings: []applicationcheck.Finding{applicationcheck.NewFinding(domainFinding)},
	})
	if err != nil {
		t.Fatalf("check.NewResult: %v", err)
	}

	var output bytes.Buffer
	if err := (adapterjsonoutput.Renderer{}).RenderCheck(&output, result); err != nil {
		t.Fatalf("RenderCheck: %v", err)
	}
	var decoded struct {
		Findings []struct {
			Code       string  `json:"code"`
			Context    string  `json:"context"`
			Source     *source `json:"source"`
			Dependency *source `json:"dependency"`
		} `json:"findings"`
	}
	if err := json.Unmarshal(output.Bytes(), &decoded); err != nil {
		t.Fatalf("decode check: %v", err)
	}
	if len(decoded.Findings) != 1 {
		t.Fatalf("findings = %+v", decoded.Findings)
	}
	finding := decoded.Findings[0]
	if finding.Code != "undeclared-context" || finding.Context != "Other" ||
		finding.Source != nil || finding.Dependency != nil {
		t.Fatalf("context finding = %+v", finding)
	}
}

type source struct {
	Unit      string `json:"unit"`
	Component string `json:"component"`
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
	hash := checkPolicyHash(t)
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

func mustCheckSummary(t *testing.T, counts domainanalysis.ResultCounts, truncated bool) domainanalysis.ResultSummary {
	t.Helper()
	summary, err := domainanalysis.NewResultSummary(counts, truncated)
	if err != nil {
		t.Fatalf("NewResultSummary: %v", err)
	}
	return summary
}

func mustBaselineFinding(
	t *testing.T,
	state domainanalysis.ResultState,
	codeValue, messageValue string,
	location *applicationcheck.Location,
) applicationcheck.Finding {
	t.Helper()
	finding, err := applicationcheck.NewBaselineFinding(applicationcheck.BaselineFindingInput{
		State:    state,
		Code:     codeValue,
		Message:  messageValue,
		Location: location,
	})
	if err != nil {
		t.Fatalf("NewBaselineFinding: %v", err)
	}
	return finding
}

func TestRenderCheckResultUsesCanonicalStructuredJSON(t *testing.T) {
	result := semanticCheckResult(t)
	var output bytes.Buffer
	if err := (adapterjsonoutput.Renderer{}).RenderCheck(&output, result); err != nil {
		t.Fatalf("RenderCheck: %v", err)
	}
	trimmed := strings.TrimSpace(output.String())
	canonical, err := jcs.Transform([]byte(trimmed))
	if err != nil {
		t.Fatalf("jcs.Transform: %v", err)
	}
	if string(canonical) != trimmed {
		t.Fatalf("output is not canonical:\n%s\n%s", trimmed, canonical)
	}
	if strings.Contains(output.String(), "/Users/") || strings.Contains(output.String(), "accepted") {
		t.Fatalf("output exposed unsafe evidence: %s", output.String())
	}

	var decoded struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
		Result     string `json:"result"`
		PolicyHash string `json:"policyHash"`
		Config     *struct {
			Path string `json:"path"`
		} `json:"config"`
		Summary struct {
			Units      int  `json:"units"`
			Edges      int  `json:"edges"`
			Violations int  `json:"violations"`
			Truncated  bool `json:"truncated"`
		} `json:"summary"`
		Findings []struct {
			ID      string `json:"id"`
			State   string `json:"state"`
			Code    string `json:"code"`
			Message string `json:"message"`
			Source  *struct {
				Unit      string `json:"unit"`
				Component string `json:"component"`
			} `json:"source"`
			Dependency *struct {
				ID   string `json:"id"`
				Kind string `json:"kind"`
			} `json:"dependency"`
			Rule     string `json:"rule"`
			Location *struct {
				Path string `json:"path"`
				Line int    `json:"line"`
			} `json:"location"`
		} `json:"findings"`
	}
	if err := json.Unmarshal([]byte(trimmed), &decoded); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if decoded.APIVersion != "valado.soulcodex.link/v1alpha1" || decoded.Kind != "CheckResult" ||
		decoded.Result != "violation" || decoded.PolicyHash == "" {
		t.Fatalf("envelope = %+v", decoded)
	}
	if decoded.Config == nil || decoded.Config.Path != "valado.yaml" {
		t.Fatalf("config = %+v", decoded.Config)
	}
	if decoded.Summary.Units != 1 || decoded.Summary.Edges != 1 || decoded.Summary.Violations != 1 {
		t.Fatalf("summary = %+v", decoded.Summary)
	}
	if len(decoded.Findings) != 1 {
		t.Fatalf("findings = %+v", decoded.Findings)
	}
	finding := decoded.Findings[0]
	if !strings.HasPrefix(finding.ID, "f1_") || finding.State != "violation" ||
		finding.Code != "dependency-not-allowed" ||
		finding.Source == nil || finding.Source.Unit != "internal/app/service" ||
		finding.Source.Component != "app" ||
		finding.Dependency == nil || finding.Dependency.ID != "example.com/module/internal/domain" ||
		finding.Dependency.Kind != "project" || finding.Rule != "app-deps" ||
		finding.Location == nil || finding.Location.Path != "internal/app/service.go" ||
		finding.Location.Line != 7 {
		t.Fatalf("finding = %+v", finding)
	}
}

func TestRenderCheckBaselineOmitsIDAndHash(t *testing.T) {
	location, err := applicationcheck.NewLocation(mustLogicalPath(t, "policy/valado.yaml"), 4, 12)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	finding, err := applicationcheck.NewBaselineResult(applicationcheck.ResultInput{
		State:   domainanalysis.StateInvalidPolicy,
		Config:  mustLogicalPath(t, "policy/valado.yaml"),
		Summary: mustCheckSummary(t, domainanalysis.ResultCounts{InvalidPolicy: 1}, false),
		Findings: []applicationcheck.Finding{mustBaselineFinding(t,
			domainanalysis.StateInvalidPolicy,
			"invalid-selector",
			"a policy selector is invalid",
			&location,
		)},
	})
	if err != nil {
		t.Fatalf("NewBaselineResult: %v", err)
	}
	var output bytes.Buffer
	if err := (adapterjsonoutput.Renderer{}).RenderCheck(&output, finding); err != nil {
		t.Fatalf("RenderCheck: %v", err)
	}
	if strings.Contains(output.String(), `"id"`) {
		t.Fatalf("baseline finding exposed an id: %s", output.String())
	}
	if strings.Contains(output.String(), `"policyHash"`) {
		t.Fatalf("baseline result exposed a policy hash: %s", output.String())
	}
	if !strings.Contains(output.String(), `"kind":"CheckResult"`) ||
		!strings.Contains(output.String(), `"code":"invalid-selector"`) {
		t.Fatalf("baseline JSON = %s", output.String())
	}
}
