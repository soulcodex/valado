package check_test

import (
	"testing"

	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func TestCheckAllowsExactExternalCapabilityFunctionUse(t *testing.T) {
	target := repositoryTarget(t)
	plan := externalCapabilityCheckPlan(t)
	body := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "cmd"),
		capabilityExternalPackageRecord(
			t, 2,
			"example.com/library",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
		capabilityUseRecord(
			t, 3,
			"cmd",
			"example.com/library",
			"cmd/main.go",
			5,
			"Run",
			domainanalysis.CapabilityObjectFunction,
		),
		edgeRecord(t, 4, "cmd", "example.com/library",
			domainanalysis.DependencyExternal, ""),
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
	if counts.Units != 1 || counts.Edges != 1 || counts.Violations != 0 ||
		counts.Incomplete != 0 || counts.InvalidPolicy != 0 {
		t.Fatalf("counts = %+v", counts)
	}
}

func TestCheckRejectsNonGrantableExternalCapabilityReferences(t *testing.T) {
	cases := []struct {
		name string
		use  string
		kind domainanalysis.CapabilityObjectKind
	}{
		{name: "undeclared function", use: "Other", kind: domainanalysis.CapabilityObjectFunction},
		{name: "type", use: "Thing", kind: domainanalysis.CapabilityObjectType},
		{name: "method", use: "Method", kind: domainanalysis.CapabilityObjectMethod},
		{name: "variable", use: "Value", kind: domainanalysis.CapabilityObjectVariable},
		{name: "constant", use: "Constant", kind: domainanalysis.CapabilityObjectConstant},
		{name: "blank import", use: "_", kind: domainanalysis.CapabilityObjectPackage},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			target := repositoryTarget(t)
			plan := externalCapabilityCheckPlan(t)
			members := []domainanalysis.CapabilityMember{
				mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
			}
			if testCase.kind != domainanalysis.CapabilityObjectPackage {
				members = append(members, mustCapabilityMember(t, testCase.use, testCase.kind))
			}
			body := []domainanalysis.AnalysisRecord{
				domainanalysis.NewAnalysisStartRecord(0),
				mustUnitRecord(t, 1, "cmd"),
				capabilityExternalPackageRecord(t, 2, "example.com/library", members...),
				capabilityUseRecord(
					t, 3,
					"cmd",
					"example.com/library",
					"cmd/main.go",
					5,
					testCase.use,
					testCase.kind,
				),
				edgeRecord(t, 4, "cmd", "example.com/library",
					domainanalysis.DependencyExternal, ""),
			}
			checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))

			result, err := checker.Check(t.Context(), applicationpolicy.Request{})
			if err != nil {
				t.Fatalf("Check: %v", err)
			}
			if result.State() != domainanalysis.StateViolation {
				t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
			}
			findings := result.Findings()
			if len(findings) != 1 || findings[0].Code().String() != "dependency-not-allowed" {
				t.Fatalf("findings = %+v, want dependency-not-allowed", findings)
			}
		})
	}
}

func TestCheckRejectsMismatchedExternalCapabilityTarget(t *testing.T) {
	target := repositoryTarget(t)
	plan := mustPlan(t, 10,
		[]domainpolicy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "cmd", "cmd/**"),
			mustExactImportComponent(t, "library", "example.com/library"),
			mustExactImportComponent(t, "other", "example.com/other"),
		},
		[]domainpolicy.Rule{
			mustCapabilityRule(t, "cmd-external", "cmd",
				[]string{"library-functions"},
				[]domainpolicy.AllowedKind{domainpolicy.AllowedKindExternal}),
		},
		[]domainpolicy.Capability{
			mustCapability(t, "library-functions", "other",
				"example.com/library", []string{"Run"}),
		},
	)
	body := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "cmd"),
		capabilityExternalPackageRecord(
			t, 2,
			"example.com/library",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
		edgeRecord(t, 3, "cmd", "example.com/library",
			domainanalysis.DependencyExternal, ""),
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))

	result, err := checker.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
	}
	codes := make(map[string]bool)
	for _, finding := range result.Findings() {
		codes[finding.Code().String()] = true
	}
	if !codes["capability-target-mismatch"] || !codes["dependency-not-allowed"] {
		t.Fatalf("findings = %+v, want invalid target and denied edge", result.Findings())
	}
}

func TestCheckRejectsDuplicateExternalCapabilityCandidates(t *testing.T) {
	target := repositoryTarget(t)
	plan := externalCapabilityCheckPlan(t)
	body := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		capabilityExternalPackageRecord(
			t, 1,
			"example.com/library",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
		capabilityExternalPackageRecord(
			t, 2,
			"example.com/library",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))

	result, err := checker.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "capability-package-ambiguous" {
		t.Fatalf("findings = %+v, want capability-package-ambiguous", findings)
	}
}
