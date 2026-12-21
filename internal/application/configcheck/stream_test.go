package configcheck_test

import (
	"context"
	"testing"

	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func TestCheckPassUsesOnlyVerifiedSummary(t *testing.T) {
	target := repositoryTarget(t)
	plan := testPlan(t, 10, false)
	adapter := &adapterStub{analyze: func(ctx context.Context, _ domainanalysis.AnalysisRequest, sink applicationpolicy.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error) {
		unit, err := domainanalysis.NewUnit(mustLogicalPath(t, "internal/app"))
		if err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		dependency := mustDependency(t, "fmt", domainanalysis.DependencyStandardLibrary)
		location, err := domainanalysis.NewLocation(mustLogicalPath(t, "internal/app/app.go"), 3)
		if err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		edge, err := domainanalysis.NewDependencyEdge(
			unit.LogicalPath(),
			dependency,
			domainpolicy.LogicalPath{},
			location,
		)
		if err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		unitRecord, err := domainanalysis.NewUnitRecord(1, unit)
		if err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		edgeRecord, err := domainanalysis.NewDependencyEdgeRecord(2, edge)
		if err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		return writeVerifiedStream(ctx, sink, []domainanalysis.AnalysisRecord{
			domainanalysis.NewAnalysisStartRecord(0),
			unitRecord,
			edgeRecord,
		})
	}}
	check := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)

	result, err := check.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("State() = %q, want pass", result.State())
	}
	counts := result.Summary().Counts()
	if counts.Units != 1 || counts.Edges != 1 || counts.Incomplete != 0 || counts.InvalidPolicy != 0 {
		t.Fatalf("summary counts = %+v, want one unit and one edge", counts)
	}
	findings := result.Findings()
	if findings == nil || len(findings) != 0 {
		t.Fatalf("Findings() = %#v, want an empty non-nil slice", findings)
	}
}

func TestCheckRetainsBoundedDiagnosticsAndExactCount(t *testing.T) {
	target := repositoryTarget(t)
	plan := testPlan(t, 1, false)
	adapter := &adapterStub{analyze: func(ctx context.Context, _ domainanalysis.AnalysisRequest, sink applicationpolicy.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error) {
		first := mustDiagnosticRecord(t, 1, "first-code", "First diagnostic.", "internal/app/app.go", 3)
		second := mustDiagnosticRecord(t, 2, "second-code", "Second diagnostic.", "internal/app/app.go", 4)
		return writeVerifiedStream(ctx, sink, []domainanalysis.AnalysisRecord{
			domainanalysis.NewAnalysisStartRecord(0),
			first,
			second,
		})
	}}
	check := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)

	result, err := check.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("State() = %q, want incomplete", result.State())
	}
	counts := result.Summary().Counts()
	if counts.Incomplete != 2 || counts.Units != 0 || counts.Edges != 0 {
		t.Fatalf("summary counts = %+v, want two incomplete diagnostics", counts)
	}
	if !result.Summary().Truncated() {
		t.Fatal("Truncated() = false, want true")
	}
	if _, ok := result.Report(); ok {
		t.Fatal("diagnostic result exposed a report")
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "first-code" {
		t.Fatalf("findings = %+v, want one retained first-code finding", findings)
	}
}

func TestCheckSortsVerifiedDiagnostics(t *testing.T) {
	target := repositoryTarget(t)
	plan := testPlan(t, 10, false)
	adapter := &adapterStub{analyze: func(ctx context.Context, _ domainanalysis.AnalysisRequest, sink applicationpolicy.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error) {
		first := mustDiagnosticRecord(t, 1, "z-code", "Zulu.", "internal/app/app.go", 3)
		second := mustDiagnosticRecord(t, 2, "a-code", "Alpha.", "internal/app/app.go", 4)
		return writeVerifiedStream(ctx, sink, []domainanalysis.AnalysisRecord{
			domainanalysis.NewAnalysisStartRecord(0),
			first,
			second,
		})
	}}
	check := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)

	result, err := check.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	findings := result.Findings()
	if len(findings) != 2 || findings[0].Code().String() != "a-code" || findings[1].Code().String() != "z-code" {
		t.Fatalf("findings = %+v, want sorted a-code then z-code", findings)
	}
}

func TestCheckDiscardsPartialStreamAfterVerificationFailure(t *testing.T) {
	target := repositoryTarget(t)
	plan := testPlan(t, 10, false)
	adapter := &adapterStub{analyze: func(ctx context.Context, _ domainanalysis.AnalysisRequest, sink applicationpolicy.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error) {
		unit, err := domainanalysis.NewUnit(mustLogicalPath(t, "internal/app"))
		if err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		if err := sink.Write(ctx, domainanalysis.NewAnalysisStartRecord(0)); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		record, err := domainanalysis.NewUnitRecord(1, unit)
		if err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		if err := sink.Write(ctx, record); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		if err := sink.Write(ctx, mustDiagnosticRecord(t, 2, "import-unresolved", "A diagnostic.", "internal/app/app.go", 3)); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		return domainanalysis.AnalysisSummary{}, nil
	}}
	check := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)

	result, err := check.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("State() = %q, want incomplete", result.State())
	}
	counts := result.Summary().Counts()
	if counts.Units != 0 || counts.Edges != 0 || counts.Incomplete != 1 || counts.InvalidPolicy != 0 {
		t.Fatalf("summary counts = %+v, want no partial evidence", counts)
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "analysis-incomplete" {
		t.Fatalf("findings = %+v, want one analysis-incomplete finding", findings)
	}
	if hash, ok := result.PolicyHash(); !ok || hash != plan.Hash() {
		t.Fatalf("PolicyHash() = %q, %v, want compiled hash", hash, ok)
	}
}
