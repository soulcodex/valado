package check_test

import (
	"context"
	"errors"
	"testing"

	applicationcheck "github.com/soulcodex/valado/internal/application/check"
	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func TestCheckPassUsesVerifiedCountsAndNoFindings(t *testing.T) {
	target := repositoryTarget(t)
	plan := allowPlan(t, 10)
	body := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "internal/app"),
		mustUnitRecord(t, 2, "internal/domain"),
		edgeRecord(t, 3, "internal/app", "example.com/module/internal/domain",
			domainanalysis.DependencyProject, "internal/domain"),
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))

	result, err := checker.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
	}
	counts := result.Summary().Counts()
	if counts.Units != 2 || counts.Edges != 1 || counts.Violations != 0 ||
		counts.Incomplete != 0 || counts.InvalidPolicy != 0 {
		t.Fatalf("counts = %+v", counts)
	}
	if findings := result.Findings(); len(findings) != 0 {
		t.Fatalf("pass findings = %+v", findings)
	}
}

func TestCheckDiagnosticsAndViolationsUseStatePrecedence(t *testing.T) {
	target := repositoryTarget(t)
	plan := denyPlan(t, 10)
	body := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "internal/app"),
		mustUnitRecord(t, 2, "internal/domain"),
		edgeRecord(t, 3, "internal/app", "example.com/module/internal/domain",
			domainanalysis.DependencyProject, "internal/domain"),
		diagnosticRecord(t, 4, "source-parse-failed", "a Go source file could not be parsed"),
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))

	result, err := checker.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("state = %q, want incomplete", result.State())
	}
	counts := result.Summary().Counts()
	if counts.Violations != 1 || counts.Incomplete != 1 || counts.Units != 2 || counts.Edges != 1 {
		t.Fatalf("counts = %+v", counts)
	}
	findings := result.Findings()
	if len(findings) != 2 {
		t.Fatalf("findings = %+v", findings)
	}
	if findingID(t, findings[0]).String() >= findingID(t, findings[1]).String() {
		t.Fatalf("findings are not sorted by ID: %s, %s", findingID(t, findings[0]), findingID(t, findings[1]))
	}
}

func TestCheckVerifierFailureDiscardsPartialEvaluation(t *testing.T) {
	target := repositoryTarget(t)
	plan := denyPlan(t, 10)
	adapter := &adapterStub{analyze: func(ctx context.Context, _ domainanalysis.AnalysisRequest, sink applicationpolicy.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error) {
		if err := sink.Write(ctx, domainanalysis.NewAnalysisStartRecord(0)); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		if err := sink.Write(ctx, mustUnitRecord(t, 1, "internal/app")); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		return domainanalysis.AnalysisSummary{}, errors.New("adapter stopped")
	}}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)

	result, err := checker.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("state = %q", result.State())
	}
	counts := result.Summary().Counts()
	if counts.Units != 0 || counts.Edges != 0 || counts.Violations != 0 || counts.Incomplete != 1 {
		t.Fatalf("partial evaluation leaked into counts: %+v", counts)
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "analysis-incomplete" {
		t.Fatalf("findings = %+v", findings)
	}
	if _, ok := findings[0].ID(); !ok {
		t.Fatal("analysis-incomplete finding has no ID")
	}
}

func TestCheckRetainsBoundedSmallestIDsAndExactCounts(t *testing.T) {
	target := repositoryTarget(t)
	plan := denyPlan(t, 1)
	build := func(order []int) []domainanalysis.AnalysisRecord {
		t.Helper()
		body := make([]domainanalysis.AnalysisRecord, 0, len(order)+1)
		body = append(body, domainanalysis.NewAnalysisStartRecord(0))
		sequence := domainanalysis.RecordSequence(1)
		for _, item := range order {
			var record domainanalysis.AnalysisRecord
			switch item {
			case 0:
				record = mustUnitRecord(t, sequence, "internal/app")
			case 1:
				record = mustUnitRecord(t, sequence, "internal/domain")
			case 2:
				record = edgeRecord(t, sequence, "internal/app", "example.com/module/internal/domain",
					domainanalysis.DependencyProject, "internal/domain")
			case 3:
				record = edgeRecord(t, sequence, "internal/app", "example.com/module/internal/other",
					domainanalysis.DependencyProject, "internal/domain")
			case 4:
				record = edgeRecord(t, sequence, "internal/app", "example.com/module/internal/third",
					domainanalysis.DependencyProject, "internal/domain")
			}
			body = append(body, record)
			sequence++
		}
		return body
	}
	run := func(order []int) applicationcheck.Result {
		t.Helper()
		checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(build(order)))
		result, err := checker.Check(t.Context(), applicationpolicy.Request{})
		if err != nil {
			t.Fatalf("Check: %v", err)
		}
		return result
	}

	first := run([]int{0, 1, 2, 3, 4})
	if first.State() != domainanalysis.StateViolation {
		t.Fatalf("state = %q", first.State())
	}
	counts := first.Summary().Counts()
	if counts.Violations != 3 {
		t.Fatalf("violations = %d, want 3 exact", counts.Violations)
	}
	if !first.Summary().Truncated() {
		t.Fatal("truncated = false, want true")
	}
	findings := first.Findings()
	if len(findings) != 1 {
		t.Fatalf("retained findings = %d, want 1", len(findings))
	}

	second := run([]int{4, 2, 3, 0, 1})
	if !second.Summary().Truncated() {
		t.Fatal("permuted result lost truncation")
	}
	secondFindings := second.Findings()
	if len(secondFindings) != 1 {
		t.Fatalf("permuted result retained %d findings", len(secondFindings))
	}
	if findingID(t, secondFindings[0]) != findingID(t, findings[0]) {
		t.Fatalf("retention depends on evidence order: %s != %s", findingID(t, secondFindings[0]), findingID(t, findings[0]))
	}
}

func TestCheckUnclassifiedSourceSuppressesEdgeDecisions(t *testing.T) {
	target := repositoryTarget(t)
	plan := mustPlan(t, 10,
		[]domainpolicy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "domain", "internal/domain/**"),
		},
		nil,
		nil,
	)
	body := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "internal/app"),
		edgeRecord(t, 2, "internal/app", "example.com/module/internal/domain",
			domainanalysis.DependencyProject, "internal/domain"),
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))

	result, err := checker.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateViolation {
		t.Fatalf("state = %q", result.State())
	}
	counts := result.Summary().Counts()
	if counts.Violations != 1 {
		t.Fatalf("violations = %d, want one unclassified-unit finding only", counts.Violations)
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "unclassified-first-party-unit" {
		t.Fatalf("findings = %+v", findings)
	}
}

func TestCheckAmbiguousSourceRulePrecedesOtherStates(t *testing.T) {
	target := repositoryTarget(t)
	plan := mustPlan(t, 10,
		[]domainpolicy.Component{
			mustPathComponent(t, "app", "internal/**"),
			mustPathComponent(t, "infra", "internal/app/**"),
		},
		[]domainpolicy.Rule{
			mustRule(t, "app-deps", "app", nil, nil),
			mustRule(t, "infra-deps", "infra", nil, nil),
		},
		nil,
	)
	body := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "internal/app"),
		diagnosticRecord(t, 2, "source-parse-failed", "a Go source file could not be parsed"),
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))

	result, err := checker.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %q, want invalid-policy", result.State())
	}
	counts := result.Summary().Counts()
	if counts.InvalidPolicy != 1 || counts.Incomplete != 1 {
		t.Fatalf("counts = %+v", counts)
	}
	foundAmbiguous := false
	for _, finding := range result.Findings() {
		if finding.Code().String() == "ambiguous-source-rule" {
			foundAmbiguous = true
		}
	}
	if !foundAmbiguous {
		t.Fatalf("findings = %+v, want ambiguous-source-rule", result.Findings())
	}
}
