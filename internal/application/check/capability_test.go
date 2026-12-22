package check_test

import (
	"testing"

	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

func TestCheckAllowsExactCapabilityFunctionUse(t *testing.T) {
	target := repositoryTarget(t)
	plan := capabilityCheckPlan(t)
	body := capabilityPassBody(t)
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
func TestCheckRejectsNonGrantableCapabilityReferences(t *testing.T) {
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
			plan := capabilityCheckPlan(t)
			members := []domainanalysis.CapabilityMember{
				mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
			}
			if testCase.kind != domainanalysis.CapabilityObjectPackage {
				members = append(members, mustCapabilityMember(t, testCase.use, testCase.kind))
			}
			body := []domainanalysis.AnalysisRecord{
				domainanalysis.NewAnalysisStartRecord(0),
				mustUnitRecord(t, 1, "cmd"),
				capabilityPackageRecord(
					t, 2,
					"example.com/app/internal/app",
					"internal/app",
					members...,
				),
				capabilityUseRecord(
					t, 3,
					"cmd",
					"example.com/app/internal/app",
					"cmd/main.go",
					5,
					testCase.use,
					testCase.kind,
				),
				edgeRecord(t, 4, "cmd", "example.com/app/internal/app",
					domainanalysis.DependencyProject, "internal/app"),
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
			capability, ok := findings[0].Subject().Capability()
			if !ok || capability.String() != "run-entrypoint" {
				t.Fatalf("finding capability = %q, %v, want run-entrypoint", capability, ok)
			}
		})
	}
}

func TestCheckRejectsSiblingAndSameNamePackages(t *testing.T) {
	cases := []struct {
		name       string
		dependency string
		target     string
	}{
		{
			name:       "sibling package",
			dependency: "example.com/app/internal/app/sub",
			target:     "internal/app/sub",
		},
		{
			name:       "same function name in another package",
			dependency: "example.com/app/internal/other",
			target:     "internal/other",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			target := repositoryTarget(t)
			plan := capabilityCheckPlan(t)
			body := []domainanalysis.AnalysisRecord{
				domainanalysis.NewAnalysisStartRecord(0),
				mustUnitRecord(t, 1, "cmd"),
				capabilityPackageRecord(
					t, 2,
					"example.com/app/internal/app",
					"internal/app",
					mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
				),
				edgeRecord(t, 3, "cmd", testCase.dependency,
					domainanalysis.DependencyProject, testCase.target),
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

func TestCheckRejectsInvalidCapabilityDeclarations(t *testing.T) {
	cases := []struct {
		name string
		body func(t *testing.T) []domainanalysis.AnalysisRecord
		code string
	}{
		{
			name: "missing function",
			body: func(t *testing.T) []domainanalysis.AnalysisRecord {
				return []domainanalysis.AnalysisRecord{
					domainanalysis.NewAnalysisStartRecord(0),
					capabilityPackageRecord(
						t, 1,
						"example.com/app/internal/app",
						"internal/app",
					),
				}
			},
			code: "capability-function-missing",
		},
		{
			name: "target mismatch",
			body: func(t *testing.T) []domainanalysis.AnalysisRecord {
				return []domainanalysis.AnalysisRecord{
					domainanalysis.NewAnalysisStartRecord(0),
					capabilityPackageRecord(
						t, 1,
						"example.com/app/internal/app",
						"cmd",
						mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
					),
				}
			},
			code: "capability-target-mismatch",
		},
		{
			name: "ambiguous package",
			body: func(t *testing.T) []domainanalysis.AnalysisRecord {
				return []domainanalysis.AnalysisRecord{
					domainanalysis.NewAnalysisStartRecord(0),
					capabilityPackageRecord(
						t, 1,
						"example.com/app/internal/app",
						"internal/app",
						mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
					),
					capabilityPackageRecord(
						t, 2,
						"example.com/app/internal/app",
						"internal/other",
						mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
					),
				}
			},
			code: "capability-package-ambiguous",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			target := repositoryTarget(t)
			plan := capabilityCheckPlan(t)
			checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan},
				staticAdapter(testCase.body(t)))

			result, err := checker.Check(t.Context(), applicationpolicy.Request{})
			if err != nil {
				t.Fatalf("Check: %v", err)
			}
			if result.State() != domainanalysis.StateInvalidPolicy {
				t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
			}
			findings := result.Findings()
			if len(findings) != 1 || findings[0].Code().String() != testCase.code {
				t.Fatalf("findings = %+v, want %s", findings, testCase.code)
			}
		})
	}
}

func TestCheckCapabilityResolutionFailureRemainsIncomplete(t *testing.T) {
	target := repositoryTarget(t)
	plan := capabilityCheckPlan(t)
	body := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		diagnosticRecord(t, 1, "package-type-check-failed", "a Go package could not be type checked"),
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))

	result, err := checker.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
	}
	counts := result.Summary().Counts()
	if counts.Incomplete != 1 || counts.InvalidPolicy != 0 {
		t.Fatalf("counts = %+v, want one incomplete and no invalid-policy", counts)
	}
}
