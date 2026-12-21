package configcheck_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	applicationconfigcheck "github.com/soulcodex/valado/internal/application/configcheck"
	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func TestConfigCheckLocationRejectsRootUnit(t *testing.T) {
	if _, err := applicationconfigcheck.NewLocation(domainpolicy.NewRootLogicalPath(), 1, 0); err == nil {
		t.Fatal("config check location accepted the repository root unit")
	}
}

func TestValidateAtReturnsTheExactValidatedPlanOnlyForPass(t *testing.T) {
	target := repositoryTarget(t)
	plan := testPlan(t, 10, false)
	adapter := &adapterStub{analyze: func(ctx context.Context, _ domainanalysis.AnalysisRequest, sink applicationpolicy.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error) {
		return writeVerifiedStream(ctx, sink, []domainanalysis.AnalysisRecord{
			domainanalysis.NewAnalysisStartRecord(0),
		})
	}}
	check := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)
	at := time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC)

	validation, err := check.ValidateAt(t.Context(), applicationpolicy.Request{}, at)
	if err != nil {
		t.Fatalf("ValidateAt: %v", err)
	}
	if validation.Result().State() != domainanalysis.StatePass {
		t.Fatalf("State() = %q, want pass", validation.Result().State())
	}
	validated, ok := validation.Plan()
	if !ok {
		t.Fatal("pass validation did not return its plan")
	}
	if validated.Hash() != plan.Hash() {
		t.Fatalf("plan hash = %s, want %s", validated.Hash(), plan.Hash())
	}

	code := mustCode(t, "invalid-selector")
	failure := applicationpolicy.NewFailure(applicationpolicy.FailureInvalidPolicy, code, domainpolicy.LogicalPath{}, 0, 0)
	failing := newCheck(t, targetStub{target: target}, manifestStub{failure: &failure}, &adapterStub{})
	validation, err = failing.ValidateAt(t.Context(), applicationpolicy.Request{}, at)
	if err != nil {
		t.Fatalf("ValidateAt failure: %v", err)
	}
	if validation.Result().State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("State() = %q, want invalid-policy", validation.Result().State())
	}
	if _, ok := validation.Plan(); ok {
		t.Fatal("non-pass validation returned a plan")
	}
}

func TestCheckMapsTargetFailureToSafeCompletedResult(t *testing.T) {
	code := mustCode(t, "root-missing")
	targets := targetStub{failure: failurePointer(applicationpolicy.NewFailure(
		applicationpolicy.FailureIncomplete, code, domainpolicy.LogicalPath{}, 0, 0,
	))}
	check := newCheck(t, targets, manifestStub{}, &adapterStub{})

	result, err := check.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("State() = %q, want incomplete", result.State())
	}
	if _, ok := result.PolicyHash(); ok {
		t.Fatal("target failure exposed a policy hash")
	}
	if _, ok := result.Config(); ok {
		t.Fatal("target failure exposed config provenance")
	}
	if _, ok := result.Report(); ok {
		t.Fatal("target failure exposed a report")
	}
	counts := result.Summary().Counts()
	if counts.Units != 0 || counts.Edges != 0 || counts.Incomplete != 1 || counts.InvalidPolicy != 0 {
		t.Fatalf("summary counts = %+v, want zero units/edges and one incomplete", counts)
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "root-missing" {
		t.Fatalf("findings = %+v, want one root-missing finding", findings)
	}
	if strings.Contains(findings[0].Message().String(), "/") {
		t.Fatalf("message contains a path: %q", findings[0].Message())
	}
}

func TestCheckMapsManifestFailureWithSafeLocation(t *testing.T) {
	target := repositoryTarget(t)
	code := mustCode(t, "invalid-selector")
	location := mustLogicalPath(t, "valado.yaml")
	targets := targetStub{target: target}
	manifests := manifestStub{failure: failurePointer(applicationpolicy.NewFailure(
		applicationpolicy.FailureInvalidPolicy, code, location, 4, 12,
	))}
	check := newCheck(t, targets, manifests, &adapterStub{})

	result, err := check.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("State() = %q, want invalid-policy", result.State())
	}
	if _, ok := result.PolicyHash(); ok {
		t.Fatal("manifest failure exposed a policy hash")
	}
	config, ok := result.Config()
	if !ok || config.String() != "valado.yaml" {
		t.Fatalf("Config() = %q, %v, want valado.yaml", config, ok)
	}
	if _, ok := result.Report(); ok {
		t.Fatal("manifest failure exposed a report")
	}
	counts := result.Summary().Counts()
	if counts.InvalidPolicy != 1 || counts.Incomplete != 0 {
		t.Fatalf("summary counts = %+v, want one invalid-policy", counts)
	}
	findings := result.Findings()
	if len(findings) != 1 {
		t.Fatalf("findings = %+v, want one finding", findings)
	}
	findingLocation, ok := findings[0].Location()
	if !ok || findingLocation.Path().String() != "valado.yaml" ||
		findingLocation.Line() != 4 || findingLocation.Column() != 12 {
		t.Fatalf("finding location = %+v, %v, want valado.yaml:4:12", findingLocation, ok)
	}
	if strings.Contains(findings[0].Message().String(), "absolute") {
		t.Fatalf("message leaked selector text: %q", findings[0].Message())
	}
}

func TestCheckMapsCancelledManifestToIncomplete(t *testing.T) {
	target := repositoryTarget(t)
	code := mustCode(t, "cancelled")
	targets := targetStub{target: target}
	manifests := manifestStub{failure: failurePointer(applicationpolicy.NewFailure(
		applicationpolicy.FailureIncomplete, code, target.ConfigProvenance(), 0, 0,
	))}
	check := newCheck(t, targets, manifests, &adapterStub{})

	result, err := check.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("State() = %q, want incomplete", result.State())
	}
	if counts := result.Summary().Counts(); counts.Incomplete != 1 || counts.InvalidPolicy != 0 {
		t.Fatalf("summary counts = %+v, want one incomplete", counts)
	}
}

func TestCheckMapsTargetInvalidInvocationToError(t *testing.T) {
	code := mustCode(t, "invalid-destination")
	targets := targetStub{failure: failurePointer(applicationpolicy.NewFailure(
		applicationpolicy.FailureInvalidInvocation, code, domainpolicy.LogicalPath{}, 0, 0,
	))}
	check := newCheck(t, targets, manifestStub{}, &adapterStub{})

	_, err := check.Check(t.Context(), applicationpolicy.Request{})
	if !errors.Is(err, applicationpolicy.ErrInvalidInvocation) {
		t.Fatalf("Check error = %v, want ErrInvalidInvocation", err)
	}
}
