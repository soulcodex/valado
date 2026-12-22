package textoutput_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	adaptertextoutput "github.com/soulcodex/valado/internal/adapters/output/text"
	applicationconfigcheck "github.com/soulcodex/valado/internal/application/configcheck"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func TestRenderPassFromTypedResult(t *testing.T) {
	summary, err := domainanalysis.NewResultSummary(domainanalysis.ResultCounts{
		Units: 2,
		Edges: 3,
	}, false)
	if err != nil {
		t.Fatalf("NewResultSummary: %v", err)
	}
	result, err := applicationconfigcheck.NewResult(applicationconfigcheck.ResultInput{
		State:      domainanalysis.StatePass,
		PolicyHash: testPolicyHash(t),
		Config:     mustLogicalPath(t, "policy/valado.yaml"),
		Summary:    summary,
		Findings:   []applicationconfigcheck.Finding{},
	})
	if err != nil {
		t.Fatalf("NewResult: %v", err)
	}
	hash, ok := result.PolicyHash()
	if !ok {
		t.Fatal("pass result has no policy hash")
	}
	var output bytes.Buffer
	if err := (adaptertextoutput.Renderer{}).Render(&output, result); err != nil {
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
	report := &applicationconfigcheck.Report{
		Components: []applicationconfigcheck.ComponentReport{{
			Name:         mustComponentName(t, "app"),
			Kind:         applicationconfigcheck.ComponentKindPaths,
			SourceUnits:  1,
			TargetUnits:  1,
			SelectedRule: &selectedRule,
		}},
		Overlaps: applicationconfigcheck.OverlapReport{
			Count: 1,
			Units: []applicationconfigcheck.OverlapUnit{{
				Unit: mustLogicalPath(t, "internal/app"),
				Components: []domainpolicy.ComponentName{
					mustComponentName(t, "app"),
					mustComponentName(t, "infra"),
				},
			}},
		},
		Contexts: applicationconfigcheck.ContextReport{
			Mode:            applicationconfigcheck.ContextModeDeclared,
			InferredCount:   0,
			Inferred:        []domainpolicy.ContextValue{},
			DeclaredCount:   2,
			Declared:        []domainpolicy.ContextName{mustContextName(t, "accounts"), mustContextName(t, "identity")},
			ObservedCount:   1,
			Observed:        []domainpolicy.ContextValue{mustContextValue(t, "accounts")},
			DormantCount:    1,
			Dormant:         []domainpolicy.ContextName{mustContextName(t, "identity")},
			UndeclaredCount: 0,
			Undeclared:      []domainpolicy.ContextValue{},
		},
		Coverage: applicationconfigcheck.CoverageReport{
			UnclassifiedSourceUnits: applicationconfigcheck.UnitList{
				Count: 1,
				Units: []domainpolicy.LogicalPath{mustLogicalPath(t, "internal/other")},
			},
			UnclassifiedTargetUnits: applicationconfigcheck.UnitList{Count: 0, Units: []domainpolicy.LogicalPath{}},
			AmbiguousSourceUnits:    applicationconfigcheck.UnitList{Count: 0, Units: []domainpolicy.LogicalPath{}},
		},
	}
	summary, err := domainanalysis.NewResultSummary(domainanalysis.ResultCounts{Units: 1, Edges: 1}, false)
	if err != nil {
		t.Fatalf("NewResultSummary: %v", err)
	}
	result, err := applicationconfigcheck.NewResult(applicationconfigcheck.ResultInput{
		State:      domainanalysis.StatePass,
		PolicyHash: testPolicyHash(t),
		Config:     mustLogicalPath(t, "valado.yaml"),
		Summary:    summary,
		Findings:   []applicationconfigcheck.Finding{},
		Report:     report,
	})
	if err != nil {
		t.Fatalf("NewResult: %v", err)
	}
	var output bytes.Buffer
	if err := (adaptertextoutput.Renderer{}).Render(&output, result); err != nil {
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
    ambiguous-source-units: count=0 units=[]
`
	if !strings.Contains(output.String(), want) {
		t.Fatalf("text output =\n%s\nwant report section\n%s", output.String(), want)
	}
	if strings.Contains(output.String(), "/Users/") || strings.Contains(output.String(), "dependency") {
		t.Fatalf("text report exposed unsafe evidence: %s", output.String())
	}
}

func TestRenderInvalidPolicyFindingWithSafeLocation(t *testing.T) {
	location, err := applicationconfigcheck.NewLocation(mustLogicalPath(t, "policy/valado.yaml"), 4, 12)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	finding, err := applicationconfigcheck.NewFinding(applicationconfigcheck.FindingInput{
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
	result, err := applicationconfigcheck.NewResult(applicationconfigcheck.ResultInput{
		State:    domainanalysis.StateInvalidPolicy,
		Config:   mustLogicalPath(t, "policy/valado.yaml"),
		Summary:  summary,
		Findings: []applicationconfigcheck.Finding{finding},
	})
	if err != nil {
		t.Fatalf("NewResult: %v", err)
	}
	var output bytes.Buffer
	if err := (adaptertextoutput.Renderer{}).Render(&output, result); err != nil {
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
