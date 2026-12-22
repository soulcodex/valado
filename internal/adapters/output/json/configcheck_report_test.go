package jsonoutput_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	adapterjsonoutput "github.com/soulcodex/valado/internal/adapters/output/json"
	applicationconfigcheck "github.com/soulcodex/valado/internal/application/configcheck"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func TestRenderConfigCheckReportUsesSortedSafeJSON(t *testing.T) {
	selectedRule := mustRuleID(t, "app-deps")
	report := &applicationconfigcheck.Report{
		Components: []applicationconfigcheck.ComponentReport{
			{
				Name:         mustComponentName(t, "app"),
				Kind:         applicationconfigcheck.ComponentKindPaths,
				SourceUnits:  1,
				TargetUnits:  1,
				SelectedRule: &selectedRule,
			},
			{
				Name:          mustComponentName(t, "library"),
				Kind:          applicationconfigcheck.ComponentKindImportsExact,
				ImportMatches: 1,
			},
		},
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
	summary, err := domainanalysis.NewResultSummary(domainanalysis.ResultCounts{Units: 2, Edges: 1}, false)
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
	if err := (adapterjsonoutput.Renderer{}).Render(&output, result); err != nil {
		t.Fatalf("Render: %v", err)
	}
	if strings.Contains(output.String(), "/Users/") || strings.Contains(output.String(), "dependency") {
		t.Fatalf("report JSON exposed unsafe evidence: %s", output.String())
	}
	for _, emptyArray := range []string{
		`"inferred":[]`,
		`"undeclared":[]`,
		`"unclassifiedTargetUnits":{"count":0,"units":[]}`,
		`"ambiguousSourceUnits":{"count":0,"units":[]}`,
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
