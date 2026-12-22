package check_test

import (
	"errors"
	"testing"

	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func TestCheckTargetFailureIsSafeBaseline(t *testing.T) {
	failure := applicationpolicy.NewFailure(
		applicationpolicy.FailureIncomplete,
		mustCode(t, "root-missing"),
		domainpolicy.LogicalPath{},
		0, 0,
	)
	checker := newCheck(t, targetStub{failure: failurePointer(failure)}, manifestStub{}, &adapterStub{})

	result, err := checker.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("state = %q, want incomplete", result.State())
	}
	if _, ok := result.PolicyHash(); ok {
		t.Fatal("target failure exposed a policy hash")
	}
	if _, ok := result.Config(); ok {
		t.Fatal("target failure exposed config provenance")
	}
	counts := result.Summary().Counts()
	if counts.Incomplete != 1 || counts.Units != 0 || counts.Edges != 0 {
		t.Fatalf("counts = %+v", counts)
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "root-missing" {
		t.Fatalf("findings = %+v", findings)
	}
	if _, ok := findings[0].ID(); ok {
		t.Fatal("pre-compilation finding carried an ID")
	}
}

func TestCheckManifestFailureIsSafeBaseline(t *testing.T) {
	target := repositoryTarget(t)
	failure := applicationpolicy.NewFailure(
		applicationpolicy.FailureInvalidPolicy,
		mustCode(t, "invalid-selector"),
		target.ConfigProvenance(),
		4, 12,
	)
	checker := newCheck(t, targetStub{target: target}, manifestStub{failure: failurePointer(failure)}, &adapterStub{})

	result, err := checker.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %q", result.State())
	}
	if _, ok := result.PolicyHash(); ok {
		t.Fatal("manifest failure exposed a policy hash")
	}
	config, ok := result.Config()
	if !ok || config.String() != "valado.yaml" {
		t.Fatalf("config = %v, %v", config, ok)
	}
	findings := result.Findings()
	if len(findings) != 1 {
		t.Fatalf("findings = %+v", findings)
	}
	location, ok := findings[0].Location()
	if !ok || location.Line() != 4 || location.Column() != 12 {
		t.Fatalf("location = %+v, %v", location, ok)
	}
	if _, ok := findings[0].ID(); ok {
		t.Fatal("manifest failure finding carried an ID")
	}
}

func TestCheckDescriptionFailureIsSafeIncomplete(t *testing.T) {
	target := repositoryTarget(t)
	plan := denyPlan(t, 10)
	adapter := &adapterStub{describeErr: errors.New("adapter unavailable")}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)

	result, err := checker.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("state = %q", result.State())
	}
	if _, ok := result.PolicyHash(); ok {
		t.Fatal("description failure exposed a policy hash without an adapter identity")
	}
	config, ok := result.Config()
	if !ok || config.String() != "valado.yaml" {
		t.Fatalf("config = %v, %v", config, ok)
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "analysis-incomplete" {
		t.Fatalf("findings = %+v", findings)
	}
	if _, ok := findings[0].ID(); ok {
		t.Fatal("description failure finding carried an ID without adapter identity")
	}
}

func TestCheckCapabilityDeclarationsFailClosedWithID(t *testing.T) {
	target := repositoryTarget(t)
	plan := capabilityCheckPlan(t)
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan},
		staticCheckAdapter(false, nil, mustUnitRecord(t, 1, "cmd")),
	)

	result, err := checker.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %q", result.State())
	}
	if counts := result.Summary().Counts(); counts.InvalidPolicy != 1 {
		t.Fatalf("counts = %+v", counts)
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "adapter-capability-unavailable" {
		t.Fatalf("findings = %+v", findings)
	}
	if _, ok := findings[0].ID(); !ok {
		t.Fatal("compiled capability gap finding has no ID")
	}
}
