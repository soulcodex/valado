package check_test

import (
	"context"
	"testing"

	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func mixedCapabilityCheckPlan(
	t *testing.T,
	maxFindings int,
	packagePath string,
	functions []string,
) domainpolicy.PolicyPlan {
	t.Helper()
	return mustPlan(t, maxFindings,
		[]domainpolicy.Component{
			mustPathComponent(t, "backend", "backend/**"),
			mustPathComponent(t, "frontend", "frontend/**"),
			mustPathComponent(t, "shared", "frontend/shared/**"),
		},
		[]domainpolicy.Rule{
			mustCapabilityRule(t, "backend-run", "backend",
				[]string{"backend-api"}, []domainpolicy.AllowedKind{domainpolicy.AllowedKindProject}),
			mustRule(t, "frontend-deps", "frontend",
				[]domainpolicy.TargetRef{domainpolicy.NewComponentTargetRef(mustComponentName(t, "shared"))},
				[]domainpolicy.AllowedKind{domainpolicy.AllowedKindProject}),
		},
		[]domainpolicy.Capability{
			mustCapability(t, "backend-api", "backend", packagePath, functions),
		},
	)
}

func staticCheckAdapter(
	capabilityResolution bool,
	requests *[][]domainanalysis.CapabilityRequest,
	records ...domainanalysis.AnalysisRecord,
) *adapterStub {
	return &adapterStub{
		capabilityResolution: capabilityResolution,
		analyze: func(
			ctx context.Context,
			request domainanalysis.AnalysisRequest,
			sink applicationpolicy.AnalysisRecordSink,
		) (domainanalysis.AnalysisSummary, error) {
			if requests != nil {
				*requests = append(*requests, request.Capabilities())
			}
			body := append(
				[]domainanalysis.AnalysisRecord{domainanalysis.NewAnalysisStartRecord(0)},
				records...,
			)
			return writeVerifiedStream(ctx, sink, body)
		},
	}
}

func TestCheckAcceptsDormantCapabilityWithoutForeignEvidence(t *testing.T) {
	target := repositoryTarget(t)
	plan := mixedCapabilityCheckPlan(t, 10, "example.com/missing/tool", []string{"Missing"})
	var requests [][]domainanalysis.CapabilityRequest
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan},
		staticCheckAdapter(false, &requests, mustUnitRecord(t, 1, "frontend/main.ts")),
	)

	result, err := checker.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
	}
	counts := result.Summary().Counts()
	if counts.Units != 1 || counts.Edges != 0 || counts.Violations != 0 ||
		counts.Incomplete != 0 || counts.InvalidPolicy != 0 {
		t.Fatalf("counts = %+v", counts)
	}
	if findings := result.Findings(); len(findings) != 0 {
		t.Fatalf("findings = %+v, want none", findings)
	}
	if hash, ok := result.PolicyHash(); !ok || hash != plan.Hash() {
		t.Fatalf("policy hash = %q, %v, want compiled hash", hash, ok)
	}
	if len(requests) != 1 || len(requests[0]) != 0 {
		t.Fatalf("capability requests = %+v, want none", requests)
	}
}

func TestCheckEnforcesOrdinaryRulesWithDormantCapabilities(t *testing.T) {
	target := repositoryTarget(t)
	plan := mixedCapabilityCheckPlan(t, 10, "example.com/app/backend", []string{"Run"})
	denied := []domainanalysis.AnalysisRecord{
		mustUnitRecord(t, 1, "frontend/main.ts"),
		edgeRecord(t, 2, "frontend/main.ts", "frontend/forbidden.ts",
			domainanalysis.DependencyProject, "frontend/forbidden.ts"),
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan},
		staticCheckAdapter(false, nil, denied...),
	)

	result, err := checker.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateViolation {
		t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
	}
	counts := result.Summary().Counts()
	if counts.Units != 1 || counts.Edges != 1 || counts.Violations != 1 ||
		counts.InvalidPolicy != 0 {
		t.Fatalf("counts = %+v", counts)
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "dependency-not-allowed" {
		t.Fatalf("findings = %+v, want dependency-not-allowed", findings)
	}
	repaired := newCheck(t, targetStub{target: target}, manifestStub{plan: plan},
		staticCheckAdapter(false, nil, mustUnitRecord(t, 1, "frontend/main.ts")),
	)
	passed, err := repaired.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("repaired Check: %v", err)
	}
	if passed.State() != domainanalysis.StatePass {
		t.Fatalf("repaired state = %q (%+v)", passed.State(), passed.Findings())
	}
}

func TestCheckRejectsObservedCapabilityRuleWithUnsupportedAdapter(t *testing.T) {
	cases := []struct {
		name string
		unit string
		edge bool
	}{
		{name: "unit without edge", unit: "backend/api.go"},
		{name: "nominal TypeScript unit", unit: "backend/feature.ts"},
		{name: "capability edge guarded", unit: "backend/api.go", edge: true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			target := repositoryTarget(t)
			plan := mixedCapabilityCheckPlan(t, 10, "example.com/app/backend", []string{"Run"})
			records := []domainanalysis.AnalysisRecord{
				mustUnitRecord(t, 1, testCase.unit),
			}
			if testCase.edge {
				records = append(records, edgeRecord(t, 2, testCase.unit,
					"example.com/app/backend", domainanalysis.DependencyProject, "backend"))
			}
			var requests [][]domainanalysis.CapabilityRequest
			checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan},
				staticCheckAdapter(false, &requests, records...),
			)

			result, err := checker.Check(t.Context(), applicationpolicy.Request{})
			if err != nil {
				t.Fatalf("Check: %v", err)
			}
			if result.State() != domainanalysis.StateInvalidPolicy {
				t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
			}
			counts := result.Summary().Counts()
			if counts.Units != 1 || counts.Violations != 0 || counts.InvalidPolicy != 1 {
				t.Fatalf("counts = %+v, want no fallthrough violation", counts)
			}
			findings := result.Findings()
			if len(findings) != 1 ||
				findings[0].Code().String() != "adapter-capability-unavailable" {
				t.Fatalf("findings = %+v, want adapter-capability-unavailable", findings)
			}
			if _, ok := findings[0].ID(); !ok {
				t.Fatal("compiled capability refusal has no ID")
			}
			if hash, ok := result.PolicyHash(); !ok || hash != plan.Hash() {
				t.Fatalf("policy hash = %q, %v, want compiled hash", hash, ok)
			}
			if len(requests) != 1 || len(requests[0]) != 0 {
				t.Fatalf("capability requests = %+v, want none", requests)
			}
		})
	}
}

func TestCheckRejectsLateCapabilityRuleBeyondRetention(t *testing.T) {
	target := repositoryTarget(t)
	plan := mixedCapabilityCheckPlan(t, 1, "example.com/app/backend", []string{"Run"})
	records := []domainanalysis.AnalysisRecord{
		mustUnitRecord(t, 1, "frontend/main.ts"),
		edgeRecord(t, 2, "frontend/main.ts", "frontend/first.ts",
			domainanalysis.DependencyProject, "frontend/first.ts"),
		edgeRecord(t, 3, "frontend/main.ts", "frontend/second.ts",
			domainanalysis.DependencyProject, "frontend/second.ts"),
		mustUnitRecord(t, 4, "backend/late.go"),
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan},
		staticCheckAdapter(false, nil, records...),
	)

	result, err := checker.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %q (%+v), want invalid-policy", result.State(), result.Findings())
	}
	if !result.Summary().Truncated() {
		t.Fatal("Truncated() = false, want true")
	}
	counts := result.Summary().Counts()
	if counts.Violations != 2 || counts.InvalidPolicy != 1 {
		t.Fatalf("counts = %+v, want exact counts beyond retention", counts)
	}
}

func TestCheckDormantCapabilityWithDiagnosticRemainsIncomplete(t *testing.T) {
	target := repositoryTarget(t)
	plan := mixedCapabilityCheckPlan(t, 10, "example.com/app/backend", []string{"Run"})
	var requests [][]domainanalysis.CapabilityRequest
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan},
		staticCheckAdapter(false, &requests,
			mustUnitRecord(t, 1, "frontend/main.ts"),
			diagnosticRecord(t, 2, "source-parse-failed", "a source file could not be parsed"),
		),
	)

	result, err := checker.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("state = %q (%+v), want incomplete", result.State(), result.Findings())
	}
	counts := result.Summary().Counts()
	if counts.Incomplete != 1 || counts.InvalidPolicy != 0 {
		t.Fatalf("counts = %+v, want incomplete without invalid-policy", counts)
	}
	if len(requests) != 1 || len(requests[0]) != 0 {
		t.Fatalf("capability requests = %+v, want none", requests)
	}
}
