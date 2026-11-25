package jsonoutput_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/gowebpki/jcs"
	jsonoutput "github.com/soulcodex/valado/internal/adapters/output/json"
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

func TestRenderConfigCheckReportUsesSortedSafeJSON(t *testing.T) {
	selectedRule := mustRuleID(t, "app-deps")
	report := &configcheck.Report{
		Components: []configcheck.ComponentReport{
			{
				Name:         mustComponentName(t, "app"),
				Kind:         configcheck.ComponentKindPaths,
				SourceUnits:  1,
				TargetUnits:  1,
				SelectedRule: &selectedRule,
			},
			{
				Name:          mustComponentName(t, "library"),
				Kind:          configcheck.ComponentKindImportsExact,
				ImportMatches: 1,
			},
		},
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
	summary, err := domainanalysis.NewResultSummary(domainanalysis.ResultCounts{Units: 2, Edges: 1}, false)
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
	if err := (jsonoutput.Renderer{}).Render(&output, result); err != nil {
		t.Fatalf("Render: %v", err)
	}
	if strings.Contains(output.String(), "/Users/") || strings.Contains(output.String(), "dependency") {
		t.Fatalf("report JSON exposed unsafe evidence: %s", output.String())
	}
	for _, emptyArray := range []string{
		`"inferred":[]`,
		`"undeclared":[]`,
		`"unclassifiedTargetUnits":{"count":0,"units":[]}`,
		`"tiedSourceUnits":{"count":0,"units":[]}`,
	} {
		if !strings.Contains(output.String(), emptyArray) {
			t.Fatalf("report JSON lost %s: %s", emptyArray, output.String())
		}
	}

	var decoded struct {
		Report struct {
			Components []struct {
				Name          string `json:"name"`
				Kind          string `json:"kind"`
				SourceUnits   int    `json:"sourceUnits"`
				TargetUnits   int    `json:"targetUnits"`
				ImportMatches int    `json:"importMatches"`
				SelectedRule  string `json:"selectedRule"`
			} `json:"components"`
			Overlaps struct {
				Count int `json:"count"`
				Units []struct {
					Unit       string   `json:"unit"`
					Components []string `json:"components"`
				} `json:"units"`
			} `json:"overlaps"`
			Contexts struct {
				Mode            string   `json:"mode"`
				InferredCount   int      `json:"inferredCount"`
				Inferred        []string `json:"inferred"`
				DeclaredCount   int      `json:"declaredCount"`
				Declared        []string `json:"declared"`
				ObservedCount   int      `json:"observedCount"`
				Observed        []string `json:"observed"`
				DormantCount    int      `json:"dormantCount"`
				Dormant         []string `json:"dormant"`
				UndeclaredCount int      `json:"undeclaredCount"`
				Undeclared      []string `json:"undeclared"`
			} `json:"contexts"`
			Coverage struct {
				UnclassifiedSourceUnits struct {
					Count int      `json:"count"`
					Units []string `json:"units"`
				} `json:"unclassifiedSourceUnits"`
			} `json:"coverage"`
		} `json:"report"`
	}
	if err := json.Unmarshal(output.Bytes(), &decoded); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	components := decoded.Report.Components
	if len(components) != 2 || components[0].Name != "app" || components[1].Name != "library" {
		t.Fatalf("components = %+v, want sorted app then library", components)
	}
	if components[0].Kind != "paths" || components[0].SourceUnits != 1 ||
		components[0].TargetUnits != 1 || components[0].SelectedRule != "app-deps" {
		t.Fatalf("app component = %+v", components[0])
	}
	if components[1].Kind != "imports.exact" || components[1].ImportMatches != 1 ||
		components[1].SelectedRule != "" {
		t.Fatalf("library component = %+v", components[1])
	}
	if decoded.Report.Overlaps.Count != 1 || len(decoded.Report.Overlaps.Units) != 1 ||
		decoded.Report.Overlaps.Units[0].Unit != "internal/app" ||
		len(decoded.Report.Overlaps.Units[0].Components) != 2 ||
		decoded.Report.Overlaps.Units[0].Components[0] != "app" ||
		decoded.Report.Overlaps.Units[0].Components[1] != "infra" {
		t.Fatalf("overlaps = %+v", decoded.Report.Overlaps)
	}
	if decoded.Report.Contexts.Mode != "declared" ||
		decoded.Report.Contexts.InferredCount != 0 ||
		decoded.Report.Contexts.DeclaredCount != 2 ||
		len(decoded.Report.Contexts.Declared) != 2 ||
		decoded.Report.Contexts.Declared[1] != "identity" ||
		decoded.Report.Contexts.ObservedCount != 1 ||
		len(decoded.Report.Contexts.Observed) != 1 ||
		decoded.Report.Contexts.Observed[0] != "accounts" ||
		decoded.Report.Contexts.DormantCount != 1 ||
		len(decoded.Report.Contexts.Dormant) != 1 ||
		decoded.Report.Contexts.Dormant[0] != "identity" ||
		decoded.Report.Contexts.UndeclaredCount != 0 {
		t.Fatalf("contexts = %+v", decoded.Report.Contexts)
	}
	if decoded.Report.Coverage.UnclassifiedSourceUnits.Count != 1 ||
		len(decoded.Report.Coverage.UnclassifiedSourceUnits.Units) != 1 ||
		decoded.Report.Coverage.UnclassifiedSourceUnits.Units[0] != "internal/other" {
		t.Fatalf("coverage = %+v", decoded.Report.Coverage)
	}
}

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
	result, err := check.NewResult(check.ResultInput{
		State:      domainanalysis.StateViolation,
		PolicyHash: hash,
		Config:     mustLogicalPath(t, "valado.yaml"),
		Summary: mustCheckSummary(t, domainanalysis.ResultCounts{
			Units:      1,
			Violations: 1,
		}, false),
		Findings: []check.Finding{check.NewFinding(domainFinding)},
	})
	if err != nil {
		t.Fatalf("check.NewResult: %v", err)
	}

	var output bytes.Buffer
	if err := (jsonoutput.Renderer{}).RenderCheck(&output, result); err != nil {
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

func checkPolicyHash(t *testing.T) policy.PolicyHash {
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
	location *check.Location,
) check.Finding {
	t.Helper()
	finding, err := check.NewBaselineFinding(check.BaselineFindingInput{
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
	if err := (jsonoutput.Renderer{}).RenderCheck(&output, result); err != nil {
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
	location, err := check.NewLocation(mustLogicalPath(t, "policy/valado.yaml"), 4, 12)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	finding, err := check.NewBaselineResult(check.ResultInput{
		State:   domainanalysis.StateInvalidPolicy,
		Config:  mustLogicalPath(t, "policy/valado.yaml"),
		Summary: mustCheckSummary(t, domainanalysis.ResultCounts{InvalidPolicy: 1}, false),
		Findings: []check.Finding{mustBaselineFinding(t,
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
	if err := (jsonoutput.Renderer{}).RenderCheck(&output, finding); err != nil {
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

func diffResult(t *testing.T, changeCount int, changes []policydiff.Change) policydiff.Result {
	t.Helper()
	equivalent := false
	result, err := policydiff.NewResult(policydiff.ResultInput{
		State:         domainanalysis.StatePass,
		BaseHash:      testPolicyHash(t),
		CandidateHash: testPolicyHash(t),
		Equivalent:    &equivalent,
		Changes:       changes,
		ChangeCount:   changeCount,
	})
	if err != nil {
		t.Fatalf("NewResult: %v", err)
	}
	return result
}

func TestRenderPolicyDiffUsesCanonicalSafeJSON(t *testing.T) {
	result := diffResult(t, 1, []policydiff.Change{{
		Action:   policydiff.ActionChanged,
		Entity:   policydiff.EntityLimits,
		Identity: "limits",
		Before:   &policydiff.Fragment{Limits: &policydiff.LimitsFragment{MaxFindings: 10}},
		After:    &policydiff.Fragment{Limits: &policydiff.LimitsFragment{MaxFindings: 11}},
	}})
	var output bytes.Buffer
	if err := (jsonoutput.Renderer{}).RenderDiff(&output, result); err != nil {
		t.Fatalf("RenderDiff: %v", err)
	}
	if !strings.Contains(output.String(), `"kind":"PolicyDiffResult"`) ||
		!strings.Contains(output.String(), `"equivalent":false`) ||
		!strings.Contains(output.String(), `"summary":{"changes":1,"truncated":false}`) ||
		!strings.Contains(output.String(), `"before":{"limits":{"maxFindings":10}}`) ||
		!strings.Contains(output.String(), `"after":{"limits":{"maxFindings":11}}`) ||
		!strings.Contains(output.String(), `"action":"changed"`) {
		t.Fatalf("JSON output = %s", output.String())
	}
	if strings.Contains(output.String(), `"findings":null`) ||
		strings.Contains(output.String(), `"changes":null`) {
		t.Fatalf("JSON output contains null arrays: %s", output.String())
	}
	var decoded map[string]any
	if err := json.Unmarshal(output.Bytes(), &decoded); err != nil {
		t.Fatalf("decode JSON: %v", err)
	}
	if decoded["apiVersion"] != "valado.soulcodex.link/v1alpha1" ||
		decoded["kind"] != "PolicyDiffResult" || decoded["result"] != "pass" {
		t.Fatalf("decoded envelope = %+v", decoded)
	}
	if changes, ok := decoded["changes"].([]any); !ok || len(changes) != 1 {
		t.Fatalf("decoded changes = %+v", decoded["changes"])
	}
	if findings, ok := decoded["findings"].([]any); !ok || len(findings) != 0 {
		t.Fatalf("decoded findings = %+v", decoded["findings"])
	}
}

func TestRenderPolicyDiffBoundsAndFingerprints(t *testing.T) {
	result := diffResult(t, 5, []policydiff.Change{{
		Action:   policydiff.ActionChanged,
		Entity:   policydiff.EntityCapability,
		Identity: "run-entrypoint",
		Before: &policydiff.Fragment{Capability: &policydiff.CapabilityFragment{
			Name:          "run-entrypoint",
			Target:        "app",
			Package:       "example.com/app/internal/app",
			Functions:     []string{"Run"},
			ReasonHash:    "aaaa",
			OwnerHash:     "bbbb",
			ReferenceHash: "cccc",
		}},
		After: &policydiff.Fragment{Capability: &policydiff.CapabilityFragment{
			Name:          "run-entrypoint",
			Target:        "app",
			Package:       "example.com/app/internal/app",
			Functions:     []string{"Run"},
			ReasonHash:    "dddd",
			OwnerHash:     "bbbb",
			ReferenceHash: "cccc",
		}},
	}})
	var output bytes.Buffer
	if err := (jsonoutput.Renderer{}).RenderDiff(&output, result); err != nil {
		t.Fatalf("RenderDiff: %v", err)
	}
	if !strings.Contains(output.String(), `"summary":{"changes":5,"truncated":true}`) {
		t.Fatalf("summary is not bounded: %s", output.String())
	}
	if !strings.Contains(output.String(), `"reasonHash":"aaaa"`) ||
		strings.Contains(output.String(), "secret") {
		t.Fatalf("capability metadata was not projected safely: %s", output.String())
	}
}

func TestRenderPolicyDiffNonPassCarriesSideFindingsOnly(t *testing.T) {
	message := mustMessage(t, "the policy file resolves outside the repository root")
	result, err := policydiff.NewResult(policydiff.ResultInput{
		State: domainanalysis.StateIncomplete,
		Findings: []policydiff.Finding{{
			Side:    policydiff.SideBase,
			State:   domainanalysis.StateIncomplete,
			Code:    mustCode(t, "config-outside-root"),
			Message: message,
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
	if err := (jsonoutput.Renderer{}).RenderDiff(&output, result); err != nil {
		t.Fatalf("RenderDiff: %v", err)
	}
	if strings.Contains(output.String(), `"equivalent":`) ||
		strings.Contains(output.String(), `"base":`) ||
		strings.Contains(output.String(), `"candidate":`) {
		t.Fatalf("non-pass JSON fabricated comparison data: %s", output.String())
	}
	if !strings.Contains(output.String(), `"changes":[]`) ||
		!strings.Contains(output.String(), `"summary":{"changes":0,"truncated":false}`) ||
		!strings.Contains(output.String(), `"side":"base"`) {
		t.Fatalf("JSON output = %s", output.String())
	}
}
