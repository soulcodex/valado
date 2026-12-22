package configcheck_test

import (
	"testing"

	applicationconfigcheck "github.com/soulcodex/valado/internal/application/configcheck"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func TestConfigCheckReportsSourceAndTargetCoverage(t *testing.T) {
	plan := mustConfigPlan(t, 10,
		[]domainpolicy.Component{mustConfigComponent(t, "app", "internal/app/**")},
		[]domainpolicy.Rule{mustConfigRule(t, "app-deps", "app", nil, nil)},
		nil,
		nil,
	)
	result := runConfigCheckWithPlan(t, plan,
		configUnitRecord(t, 1, "internal/other"),
		configProjectEdge(t, 2, "internal/other", "example.com/app/internal/unlisted", "internal/unlisted"),
	)
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %q, want invalid-policy", result.State())
	}
	if counts := result.Summary().Counts(); counts.InvalidPolicy != 2 {
		t.Fatalf("invalid-policy = %d, want 2", counts.InvalidPolicy)
	}
	report := resultReport(t, result)
	if report.Coverage.UnclassifiedSourceUnits.Count != 1 ||
		len(report.Coverage.UnclassifiedSourceUnits.Units) != 1 ||
		report.Coverage.UnclassifiedSourceUnits.Units[0].String() != "internal/other" {
		t.Fatalf("unclassified source = %+v", report.Coverage.UnclassifiedSourceUnits)
	}
	if report.Coverage.UnclassifiedTargetUnits.Count != 1 ||
		len(report.Coverage.UnclassifiedTargetUnits.Units) != 1 ||
		report.Coverage.UnclassifiedTargetUnits.Units[0].String() != "internal/unlisted" {
		t.Fatalf("unclassified target = %+v", report.Coverage.UnclassifiedTargetUnits)
	}
	codes := make(map[string]struct{})
	for _, finding := range result.Findings() {
		codes[finding.Code().String()] = struct{}{}
	}
	for _, want := range []string{"unclassified-first-party-unit", "unclassified-first-party-target"} {
		if _, ok := codes[want]; !ok {
			t.Fatalf("codes = %v, missing %q", codes, want)
		}
	}
}

func TestConfigCheckReportsCrossComponentAmbiguity(t *testing.T) {
	plan := mustConfigPlan(t, 10,
		[]domainpolicy.Component{
			mustConfigComponent(t, "app", "internal/{context}/app/**"),
			mustConfigComponent(t, "infra", "internal/infra/**"),
		},
		[]domainpolicy.Rule{
			mustConfigRule(t, "app-deps", "app", nil, nil),
			mustConfigRule(t, "infra-deps", "infra", nil, nil),
		},
		nil,
		nil,
	)
	result := runConfigCheckWithPlan(t, plan, configUnitRecord(t, 1, "internal/infra/app"))
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %q, want invalid-policy", result.State())
	}
	report := resultReport(t, result)
	if report.Coverage.AmbiguousSourceUnits.Count != 1 ||
		len(report.Coverage.AmbiguousSourceUnits.Units) != 1 ||
		report.Coverage.AmbiguousSourceUnits.Units[0].String() != "internal/infra/app" {
		t.Fatalf("ambiguous source = %+v", report.Coverage.AmbiguousSourceUnits)
	}
	if report.Overlaps.Count != 1 || len(report.Overlaps.Units) != 1 ||
		len(report.Overlaps.Units[0].Components) != 2 {
		t.Fatalf("overlaps = %+v, want one two-component overlap", report.Overlaps)
	}
	if result.Findings()[0].Code().String() != "ambiguous-source-rule" {
		t.Fatalf("findings = %+v, want ambiguous-source-rule", result.Findings())
	}
}

func TestConfigCheckReportsComponentCountsOverlapAndImportMatches(t *testing.T) {
	plan := mustConfigPlan(t, 10,
		[]domainpolicy.Component{
			mustConfigComponent(t, "app", "internal/**"),
			mustConfigComponent(t, "infra", "internal/app/**"),
			mustConfigExactComponent(t, "library", "example.com/library"),
		},
		[]domainpolicy.Rule{
			mustConfigRule(t, "app-deps", "app", nil, nil),
		},
		nil,
		nil,
	)
	result := runConfigCheckWithPlan(t, plan,
		configUnitRecord(t, 1, "internal/app"),
		configUnitRecord(t, 2, "internal/app"),
		configProjectEdge(t, 3, "internal/app", "example.com/app/internal/app", "internal/app"),
		configExternalEdge(t, 4, "internal/app", "example.com/library"),
		configExternalEdge(t, 5, "internal/app", "example.com/library"),
	)
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
	}
	report := resultReport(t, result)
	if len(report.Components) != 3 {
		t.Fatalf("components = %+v, want three", report.Components)
	}
	byName := make(map[string]applicationconfigcheck.ComponentReport)
	for _, component := range report.Components {
		byName[component.Name.String()] = component
	}
	app := byName["app"]
	if app.Kind != applicationconfigcheck.ComponentKindPaths || app.SourceUnits != 1 ||
		app.TargetUnits != 1 || app.ImportMatches != 0 || app.SelectedRule == nil ||
		app.SelectedRule.String() != "app-deps" {
		t.Fatalf("app component = %+v", app)
	}
	infra := byName["infra"]
	if infra.SourceUnits != 1 || infra.TargetUnits != 1 || infra.SelectedRule != nil {
		t.Fatalf("infra component = %+v", infra)
	}
	library := byName["library"]
	if library.Kind != applicationconfigcheck.ComponentKindImportsExact || library.ImportMatches != 1 ||
		library.SourceUnits != 0 || library.TargetUnits != 0 || library.SelectedRule != nil {
		t.Fatalf("library component = %+v", library)
	}
	if report.Overlaps.Count != 1 || len(report.Overlaps.Units) != 1 ||
		report.Overlaps.Units[0].Unit.String() != "internal/app" ||
		len(report.Overlaps.Units[0].Components) != 2 ||
		report.Overlaps.Units[0].Components[0].String() != "app" ||
		report.Overlaps.Units[0].Components[1].String() != "infra" {
		t.Fatalf("overlaps = %+v", report.Overlaps)
	}
}

func TestConfigCheckDoesNotEvaluateOrdinaryDeniedEdges(t *testing.T) {
	plan := mustConfigPlan(t, 10,
		[]domainpolicy.Component{
			mustConfigComponent(t, "app", "internal/app/**"),
			mustConfigComponent(t, "domain", "internal/domain/**"),
		},
		[]domainpolicy.Rule{mustConfigRule(t, "app-deps", "app", nil, nil)},
		nil,
		nil,
	)
	result := runConfigCheckWithPlan(t, plan,
		configUnitRecord(t, 1, "internal/app"),
		configProjectEdge(t, 2, "internal/app", "example.com/app/internal/domain", "internal/domain"),
	)
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("state = %q (%+v), ordinary denial changed config-check validity", result.State(), result.Findings())
	}
	report := resultReport(t, result)
	for _, component := range report.Components {
		if component.Name.String() == "domain" && component.TargetUnits != 1 {
			t.Fatalf("domain target units = %d, want 1", component.TargetUnits)
		}
	}
}
