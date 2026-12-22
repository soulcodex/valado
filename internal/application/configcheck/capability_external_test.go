package configcheck_test

import (
	"testing"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func externalCapabilityPlan(
	t *testing.T,
	targetComponent, packagePath string,
) domainpolicy.PolicyPlan {
	t.Helper()
	selector, err := domainpolicy.ParseSelector("internal/**")
	if err != nil {
		t.Fatalf("ParseSelector: %v", err)
	}
	applicationName, err := domainpolicy.NewComponentName("application")
	if err != nil {
		t.Fatalf("NewComponentName: %v", err)
	}
	application, err := domainpolicy.NewPathComponent(applicationName, []domainpolicy.Selector{selector})
	if err != nil {
		t.Fatalf("NewPathComponent: %v", err)
	}
	libraryName, err := domainpolicy.NewComponentName("library")
	if err != nil {
		t.Fatalf("NewComponentName: %v", err)
	}
	libraryImport, err := domainpolicy.NewDependencyRef("example.com/library")
	if err != nil {
		t.Fatalf("NewDependencyRef: %v", err)
	}
	library, err := domainpolicy.NewExactImportComponent(libraryName, libraryImport)
	if err != nil {
		t.Fatalf("NewExactImportComponent: %v", err)
	}
	otherName, err := domainpolicy.NewComponentName("other")
	if err != nil {
		t.Fatalf("NewComponentName: %v", err)
	}
	otherImport, err := domainpolicy.NewDependencyRef("example.com/other")
	if err != nil {
		t.Fatalf("NewDependencyRef: %v", err)
	}
	other, err := domainpolicy.NewExactImportComponent(otherName, otherImport)
	if err != nil {
		t.Fatalf("NewExactImportComponent: %v", err)
	}
	capabilityName, err := domainpolicy.NewCapabilityName("library-functions")
	if err != nil {
		t.Fatalf("NewCapabilityName: %v", err)
	}
	target, err := domainpolicy.NewComponentName(targetComponent)
	if err != nil {
		t.Fatalf("NewComponentName: %v", err)
	}
	capabilityPackage, err := domainpolicy.NewDependencyRef(packagePath)
	if err != nil {
		t.Fatalf("NewDependencyRef: %v", err)
	}
	capability, err := domainpolicy.NewCapability(
		capabilityName,
		target,
		capabilityPackage,
		[]string{"Run"},
		"Invoke the shared library function.",
		"platform-team",
		"ARCH-10",
	)
	if err != nil {
		t.Fatalf("NewCapability: %v", err)
	}
	limits, err := domainpolicy.NewLimits(10)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	plan, err := domainpolicy.NewPolicyPlan(domainpolicy.PolicyPlanInput{
		Components:   []domainpolicy.Component{application, library, other},
		Capabilities: []domainpolicy.Capability{capability},
		Limits:       limits,
	})
	if err != nil {
		t.Fatalf("NewPolicyPlan: %v", err)
	}
	return plan
}

func TestCheckAcceptsExactImportExternalCapability(t *testing.T) {
	plan := externalCapabilityPlan(t, "library", "example.com/library")
	result := runConfigCheckWithPlan(t, plan,
		capabilityPackageRecord(
			t, 1,
			"example.com/library",
			domainanalysis.DependencyExternal,
			"",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
	)
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("State() = %q (%+v)", result.State(), result.Findings())
	}
	if counts := result.Summary().Counts(); counts.InvalidPolicy != 0 || counts.Incomplete != 0 {
		t.Fatalf("counts = %+v", counts)
	}
}

func TestCheckRejectsExternalCapabilityTargetMismatch(t *testing.T) {
	plan := externalCapabilityPlan(t, "library", "example.com/other")
	result := runConfigCheckWithPlan(t, plan,
		capabilityPackageRecord(
			t, 1,
			"example.com/other",
			domainanalysis.DependencyExternal,
			"",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
	)
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("State() = %q", result.State())
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "capability-target-mismatch" {
		t.Fatalf("findings = %+v, want capability-target-mismatch", findings)
	}
}

func TestCheckRejectsDuplicateExternalCapabilityCandidates(t *testing.T) {
	plan := externalCapabilityPlan(t, "library", "example.com/library")
	result := runConfigCheckWithPlan(t, plan,
		capabilityPackageRecord(
			t, 1,
			"example.com/library",
			domainanalysis.DependencyExternal,
			"",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
		capabilityPackageRecord(
			t, 2,
			"example.com/library",
			domainanalysis.DependencyExternal,
			"",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
	)
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("State() = %q", result.State())
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "capability-package-ambiguous" {
		t.Fatalf("findings = %+v, want capability-package-ambiguous", findings)
	}
}
