package configcheck_test

import (
	"context"
	"testing"

	"github.com/soulcodex/valado/internal/application/configcheck"
	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

func TestCheckRejectsUnsupportedDeclaredCapabilityBeforeAnalysis(t *testing.T) {
	target := repositoryTarget(t)
	plan := testPlan(t, 10, true)
	adapter := &adapterStub{capabilityResolution: false}
	check := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)

	result, err := check.Check(t.Context(), configcheck.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("State() = %q, want invalid-policy", result.State())
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "adapter-capability-unavailable" {
		t.Fatalf("findings = %+v, want adapter-capability-unavailable", findings)
	}
	if adapter.calls != 0 {
		t.Fatalf("Analyze called %d times, want 0", adapter.calls)
	}
	if hash, ok := result.PolicyHash(); !ok || hash != plan.Hash() {
		t.Fatalf("PolicyHash() = %q, %v, want compiled hash", hash, ok)
	}
	if config, ok := result.Config(); !ok || config != target.ConfigProvenance() {
		t.Fatalf("Config() = %q, %v, want target provenance", config, ok)
	}
	if counts := result.Summary().Counts(); counts.InvalidPolicy != 1 {
		t.Fatalf("summary counts = %+v, want one invalid-policy", counts)
	}
}

func TestCheckRunsCapabilityAwareAdapterWithTypedRequests(t *testing.T) {
	target := repositoryTarget(t)
	plan := testPlan(t, 10, true)
	adapter := &adapterStub{capabilityResolution: true}
	var requests []domainanalysis.CapabilityRequest
	adapter.analyze = func(ctx context.Context, request domainanalysis.AnalysisRequest, sink port.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error) {
		requests = request.Capabilities()
		capability := capabilityPackageRecord(
			t,
			1,
			"example.com/app/internal/app",
			domainanalysis.DependencyProject,
			"internal/app",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		)
		return writeVerifiedStream(ctx, sink, []domainanalysis.AnalysisRecord{
			domainanalysis.NewAnalysisStartRecord(0),
			capability,
		})
	}
	check := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)

	result, err := check.Check(t.Context(), configcheck.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("State() = %q, want pass (%+v)", result.State(), result.Findings())
	}
	if len(requests) != 1 || requests[0].Name().String() != "run-entrypoint" {
		t.Fatalf("capability requests = %+v, want run-entrypoint", requests)
	}
	if got := requests[0].Functions(); len(got) != 1 || got[0] != "Run" {
		t.Fatalf("capability functions = %v, want [Run]", got)
	}
}

func TestCheckRejectsMissingCapabilityFunction(t *testing.T) {
	result := runCapabilityConfigCheck(t,
		capabilityPackageRecord(
			t, 1,
			"example.com/app/internal/app",
			domainanalysis.DependencyProject,
			"internal/app",
		),
	)
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("State() = %q, want invalid-policy", result.State())
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "capability-function-missing" {
		t.Fatalf("findings = %+v, want capability-function-missing", findings)
	}
	if counts := result.Summary().Counts(); counts.InvalidPolicy != 1 {
		t.Fatalf("counts = %+v, want one invalid-policy", counts)
	}
}

func TestCheckRejectsNonFunctionCapabilityMember(t *testing.T) {
	result := runCapabilityConfigCheck(t,
		capabilityPackageRecord(
			t, 1,
			"example.com/app/internal/app",
			domainanalysis.DependencyProject,
			"internal/app",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectType),
		),
	)
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("State() = %q, want invalid-policy", result.State())
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "capability-member-not-function" {
		t.Fatalf("findings = %+v, want capability-member-not-function", findings)
	}
}

func TestCheckRejectsCapabilityTargetMismatch(t *testing.T) {
	result := runCapabilityConfigCheck(t,
		capabilityPackageRecord(
			t, 1,
			"example.com/app/internal/app",
			domainanalysis.DependencyProject,
			"app",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
	)
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("State() = %q, want invalid-policy", result.State())
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "capability-target-mismatch" {
		t.Fatalf("findings = %+v, want capability-target-mismatch", findings)
	}
}

func TestCheckRejectsMissingCapabilityPackage(t *testing.T) {
	result := runCapabilityConfigCheck(t)
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("State() = %q, want invalid-policy", result.State())
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "capability-package-missing" {
		t.Fatalf("findings = %+v, want capability-package-missing", findings)
	}
}

func TestCheckRejectsAmbiguousCapabilityPackage(t *testing.T) {
	result := runCapabilityConfigCheck(t,
		capabilityPackageRecord(
			t, 1,
			"example.com/app/internal/app",
			domainanalysis.DependencyProject,
			"internal/app",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
		capabilityPackageRecord(
			t, 2,
			"example.com/app/internal/app",
			domainanalysis.DependencyProject,
			"internal/util",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
	)
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("State() = %q, want invalid-policy", result.State())
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "capability-package-ambiguous" {
		t.Fatalf("findings = %+v, want capability-package-ambiguous", findings)
	}
}

func TestCheckCapabilityResolutionFailureRemainsIncomplete(t *testing.T) {
	result := runCapabilityConfigCheck(t,
		mustDiagnosticRecord(
			t, 1,
			"package-type-check-failed",
			"A Go package could not be type checked",
			"internal/app/app.go",
			3,
		),
	)
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("State() = %q, want incomplete", result.State())
	}
	if counts := result.Summary().Counts(); counts.Incomplete != 1 || counts.InvalidPolicy != 0 {
		t.Fatalf("counts = %+v, want one incomplete and no invalid-policy", counts)
	}
}
