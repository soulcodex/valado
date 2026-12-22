package configcheck_test

import (
	"testing"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func TestConfigCheckBoundsReportUnitsAndFindingsWithExactCounts(t *testing.T) {
	plan := mustConfigPlan(t, 1,
		[]domainpolicy.Component{mustConfigComponent(t, "app", "unused/**")},
		[]domainpolicy.Rule{mustConfigRule(t, "app-deps", "app", nil, nil)},
		nil,
		nil,
	)
	result := runConfigCheckWithPlan(t, plan,
		configUnitRecord(t, 1, "internal/a"),
		configUnitRecord(t, 2, "internal/b"),
		configUnitRecord(t, 3, "internal/c"),
	)
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %q, want invalid-policy", result.State())
	}
	if counts := result.Summary().Counts(); counts.InvalidPolicy != 3 {
		t.Fatalf("invalid-policy = %d, want exact 3", counts.InvalidPolicy)
	}
	if !result.Summary().Truncated() {
		t.Fatal("truncated = false, want true")
	}
	if len(result.Findings()) != 1 {
		t.Fatalf("findings = %+v, want one retained finding", result.Findings())
	}
	report := resultReport(t, result)
	list := report.Coverage.UnclassifiedSourceUnits
	if list.Count != 3 || len(list.Units) != 1 || list.Units[0].String() != "internal/a" {
		t.Fatalf("unclassified source list = %+v", list)
	}
}

func TestConfigCheckReportIsCopySafe(t *testing.T) {
	plan := mustConfigPlan(t, 10,
		[]domainpolicy.Component{mustConfigComponent(t, "app", "internal/{context}/app/**")},
		[]domainpolicy.Rule{mustConfigRule(t, "app-deps", "app", nil, nil)},
		nil,
		nil,
	)
	result := runConfigCheckWithPlan(t, plan, configUnitRecord(t, 1, "internal/accounts/app"))
	first, ok := result.Report()
	if !ok {
		t.Fatal("result has no report")
	}
	first.Components[0].SourceUnits = 99
	first.Contexts.Inferred[0] = mustContextValue(t, "changed")

	second, ok := result.Report()
	if !ok {
		t.Fatal("result has no report")
	}
	if second.Components[0].SourceUnits != 1 {
		t.Fatalf("source units = %d, want the stored copy", second.Components[0].SourceUnits)
	}
	if second.Contexts.Inferred[0].String() != "accounts" {
		t.Fatalf("inferred context = %q, want the stored copy", second.Contexts.Inferred[0])
	}
}

func TestConfigCheckCombinesCapabilityAndCoverageIssues(t *testing.T) {
	result := runConfigCheckWithPlan(t, testPlan(t, 10, true),
		configUnitRecord(t, 1, "cmd"),
	)
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %q, want invalid-policy", result.State())
	}
	if counts := result.Summary().Counts(); counts.InvalidPolicy != 2 {
		t.Fatalf("invalid-policy = %d, want capability plus coverage", counts.InvalidPolicy)
	}
	report := resultReport(t, result)
	if report.Coverage.UnclassifiedSourceUnits.Count != 1 ||
		report.Coverage.UnclassifiedSourceUnits.Units[0].String() != "cmd" {
		t.Fatalf("coverage = %+v, want cmd", report.Coverage.UnclassifiedSourceUnits)
	}
	codes := make(map[string]struct{})
	for _, finding := range result.Findings() {
		codes[finding.Code().String()] = struct{}{}
	}
	for _, want := range []string{"capability-package-missing", "unclassified-first-party-unit"} {
		if _, ok := codes[want]; !ok {
			t.Fatalf("codes = %v, missing %q", codes, want)
		}
	}
}
