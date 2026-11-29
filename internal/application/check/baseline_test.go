package check_test

import (
	"errors"
	"testing"

	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

func TestCheckTargetFailureIsSafeBaseline(t *testing.T) {
	failure := port.NewFailure(
		port.FailureIncomplete,
		mustCode(t, "root-missing"),
		policy.LogicalPath{},
		0, 0,
	)
	checker := newCheck(t, targetStub{failure: failurePointer(failure)}, manifestStub{}, &adapterStub{})

	result, err := checker.Check(t.Context(), port.Request{})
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
	failure := port.NewFailure(
		port.FailureInvalidPolicy,
		mustCode(t, "invalid-selector"),
		target.ConfigProvenance(),
		4, 12,
	)
	checker := newCheck(t, targetStub{target: target}, manifestStub{failure: failurePointer(failure)}, &adapterStub{})

	result, err := checker.Check(t.Context(), port.Request{})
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

	result, err := checker.Check(t.Context(), port.Request{})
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
	capabilityName, err := policy.NewCapabilityName("run-entrypoint")
	if err != nil {
		t.Fatalf("NewCapabilityName: %v", err)
	}
	packagePath, err := policy.NewDependencyRef("example.com/app/internal/app")
	if err != nil {
		t.Fatalf("NewDependencyRef: %v", err)
	}
	capability, err := policy.NewCapability(
		capabilityName,
		mustComponentName(t, "app"),
		packagePath,
		[]string{"Run"},
		"Invoke the entrypoint.",
		"platform-team",
		"ARCH-9",
	)
	if err != nil {
		t.Fatalf("NewCapability: %v", err)
	}
	plan := mustPlan(t, 10,
		[]policy.Component{mustPathComponent(t, "app", "internal/app/**")},
		nil,
		[]policy.Capability{capability},
	)
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, &adapterStub{})

	result, err := checker.Check(t.Context(), port.Request{})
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
