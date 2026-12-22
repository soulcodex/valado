package explain_test

import (
	"context"
	"errors"
	"testing"

	applicationexplain "github.com/soulcodex/valado/internal/application/explain"
	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

func TestExplainObservedViolationCarriesTargetedEvidence(t *testing.T) {
	target := repositoryTarget(t)
	plan := mustPlan(t, 10)
	checker := newCheck(t, &targetStub{target: target}, manifestStub{plan: plan},
		staticAdapter([]domainanalysis.AnalysisRecord{
			domainanalysis.NewAnalysisStartRecord(0),
			unitRecord(t, 1, "internal/app"),
		}))
	checkResult, err := checker.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	findings := checkResult.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "unclassified-first-party-unit" {
		t.Fatalf("findings = %+v", findings)
	}
	id, ok := findings[0].ID()
	if !ok {
		t.Fatal("finding has no ID")
	}

	result, err := newExplain(t, checker).Explain(t.Context(), applicationexplain.Request{FindingID: id.String()})
	if err != nil {
		t.Fatalf("Explain: %v", err)
	}
	if result.State() != domainanalysis.StateViolation {
		t.Fatalf("state = %q", result.State())
	}
	explained := result.Findings()
	if len(explained) != 1 {
		t.Fatalf("findings = %+v, want exactly the target", explained)
	}
	if explained[0].Code().String() != findings[0].Code().String() {
		t.Fatalf("explained code = %q", explained[0].Code())
	}
	explanation, ok := result.Explanation()
	if !ok {
		t.Fatal("explanation is missing")
	}
	unit, ok := explanation.SourceUnit()
	if !ok || unit.String() != "internal/app" {
		t.Fatalf("source unit = %v, %v", unit, ok)
	}
	if components := explanation.SourceComponents(); len(components) != 1 || components[0].String() != "app" {
		t.Fatalf("source components = %v", components)
	}
	if _, ok := explanation.Rule(); ok {
		t.Fatal("unclassified source carried a selected rule")
	}
	if _, ok := explanation.Target(); ok {
		t.Fatal("source-only finding carried target evidence")
	}
	hash, ok := result.PolicyHash()
	if !ok || hash != plan.Hash() {
		t.Fatalf("policy hash = %v, %v", hash, ok)
	}
	if config, ok := result.Config(); !ok || config.String() != "valado.yaml" {
		t.Fatalf("config = %v, %v", config, ok)
	}
}

func TestExplainNoMatchReportsFindingNotObserved(t *testing.T) {
	target := repositoryTarget(t)
	plan := mustPlan(t, 10)
	checker := newCheck(t, &targetStub{target: target}, manifestStub{plan: plan},
		staticAdapter([]domainanalysis.AnalysisRecord{
			domainanalysis.NewAnalysisStartRecord(0),
			unitRecord(t, 1, "internal/app"),
		}))
	result, err := newExplain(t, checker).Explain(t.Context(), applicationexplain.Request{
		FindingID: "f1_0000000000000000000000000000000000000000000000000000000000000000",
	})
	if err != nil {
		t.Fatalf("Explain: %v", err)
	}
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("state = %q, want incomplete", result.State())
	}
	if _, ok := result.Explanation(); ok {
		t.Fatal("no-match result synthesized an explanation")
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "finding-not-observed" {
		t.Fatalf("findings = %+v", findings)
	}
	if _, ok := findings[0].ID(); ok {
		t.Fatal("finding-not-observed carried a stable finding ID")
	}
	counts := result.Summary().Counts()
	if counts.Incomplete != 1 || counts.Violations != 1 {
		t.Fatalf("counts = %+v, want the run counts plus one explain-level incomplete", counts)
	}
}

func TestExplainBlockingRunPreservesEvidence(t *testing.T) {
	t.Run("incomplete", func(t *testing.T) {
		target := repositoryTarget(t)
		plan := mustPlan(t, 10)
		checker := newCheck(t, &targetStub{target: target}, manifestStub{plan: plan},
			staticAdapter([]domainanalysis.AnalysisRecord{
				domainanalysis.NewAnalysisStartRecord(0),
				diagnosticRecord(t, 1, "source-parse-failed", "a Go source file could not be parsed"),
			}))
		result, err := newExplain(t, checker).Explain(t.Context(), applicationexplain.Request{
			FindingID: "f1_0000000000000000000000000000000000000000000000000000000000000000",
		})
		if err != nil {
			t.Fatalf("Explain: %v", err)
		}
		if result.State() != domainanalysis.StateIncomplete {
			t.Fatalf("state = %q, want incomplete", result.State())
		}
		if _, ok := result.Explanation(); ok {
			t.Fatal("incomplete run released an explanation")
		}
		findings := result.Findings()
		if len(findings) != 1 || findings[0].Code().String() != "source-parse-failed" {
			t.Fatalf("findings = %+v, want blocking diagnostics", findings)
		}
	})

	t.Run("invalid policy", func(t *testing.T) {
		target := repositoryTarget(t)
		failure := applicationpolicy.NewFailure(
			applicationpolicy.FailureInvalidPolicy,
			mustCode(t, "invalid-selector"),
			target.ConfigProvenance(),
			4, 12,
		)
		checker := newCheck(t, &targetStub{target: target}, manifestStub{failure: &failure}, &adapterStub{})
		result, err := newExplain(t, checker).Explain(t.Context(), applicationexplain.Request{
			FindingID: "f1_0000000000000000000000000000000000000000000000000000000000000000",
		})
		if err != nil {
			t.Fatalf("Explain: %v", err)
		}
		if result.State() != domainanalysis.StateInvalidPolicy {
			t.Fatalf("state = %q, want invalid-policy", result.State())
		}
		if _, ok := result.Explanation(); ok {
			t.Fatal("invalid policy released an explanation")
		}
		findings := result.Findings()
		if len(findings) != 1 || findings[0].Code().String() != "invalid-selector" {
			t.Fatalf("findings = %+v", findings)
		}
	})
}

func TestExplainParsesIDBeforeTargetResolution(t *testing.T) {
	targets := &targetStub{}
	checker := newCheck(t, targets, manifestStub{}, &adapterStub{})
	result, err := newExplain(t, checker).Explain(t.Context(), applicationexplain.Request{
		FindingID: "f1_short",
		Root:      "/Users/example/secret",
	})
	if !errors.Is(err, applicationpolicy.ErrInvalidInvocation) {
		t.Fatalf("error = %v, want invalid invocation", err)
	}
	if result.State() != "" {
		t.Fatalf("result = %+v, want zero result", result)
	}
	if targets.calls != 0 {
		t.Fatalf("target resolver calls = %d, want 0", targets.calls)
	}
}

func TestExplainVerifierFailureIsBlocking(t *testing.T) {
	target := repositoryTarget(t)
	plan := mustPlan(t, 10)
	adapter := &adapterStub{analyze: func(ctx context.Context, _ domainanalysis.AnalysisRequest, sink applicationpolicy.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error) {
		if err := sink.Write(ctx, domainanalysis.NewAnalysisStartRecord(0)); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		return domainanalysis.AnalysisSummary{}, errors.New("adapter stopped")
	}}
	checker := newCheck(t, &targetStub{target: target}, manifestStub{plan: plan}, adapter)
	result, err := newExplain(t, checker).Explain(t.Context(), applicationexplain.Request{
		FindingID: "f1_0000000000000000000000000000000000000000000000000000000000000000",
	})
	if err != nil {
		t.Fatalf("Explain: %v", err)
	}
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("state = %q, want incomplete", result.State())
	}
	if _, ok := result.Explanation(); ok {
		t.Fatal("verifier failure released an explanation")
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "analysis-incomplete" {
		t.Fatalf("findings = %+v", findings)
	}
}
