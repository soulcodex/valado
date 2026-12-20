package configcheck_test

import (
	"context"
	"testing"

	"github.com/soulcodex/valado/internal/application/configcheck"
	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

func mustConfigCapabilityRule(
	t *testing.T,
	id, from string,
	capabilities []string,
	kinds []policy.AllowedKind,
) policy.Rule {
	t.Helper()
	names := make([]policy.CapabilityName, 0, len(capabilities))
	for _, value := range capabilities {
		name, err := policy.NewCapabilityName(value)
		if err != nil {
			t.Fatalf("NewCapabilityName(%q): %v", value, err)
		}
		names = append(names, name)
	}
	allow, err := policy.NewAllow(nil, names, kinds)
	if err != nil {
		t.Fatalf("NewAllow: %v", err)
	}
	ruleID, err := policy.NewRuleID(id)
	if err != nil {
		t.Fatalf("NewRuleID(%q): %v", id, err)
	}
	rule, err := policy.NewRule(
		ruleID,
		mustComponentName(t, from),
		policy.RuleKindStandard,
		allow,
	)
	if err != nil {
		t.Fatalf("NewRule(%q): %v", id, err)
	}
	return rule
}

func mustConfigCapability(
	t *testing.T,
	name, target, packagePath string,
	functions []string,
) policy.Capability {
	t.Helper()
	capabilityName, err := policy.NewCapabilityName(name)
	if err != nil {
		t.Fatalf("NewCapabilityName(%q): %v", name, err)
	}
	dependency, err := policy.NewDependencyRef(packagePath)
	if err != nil {
		t.Fatalf("NewDependencyRef(%q): %v", packagePath, err)
	}
	capability, err := policy.NewCapability(
		capabilityName,
		mustComponentName(t, target),
		dependency,
		functions,
		"Invoke the declared capability.",
		"platform-team",
		"ARCH-10",
	)
	if err != nil {
		t.Fatalf("NewCapability: %v", err)
	}
	return capability
}

func mixedCapabilityConfigPlan(
	t *testing.T,
	maxFindings int,
	packagePath string,
	functions []string,
) policy.PolicyPlan {
	t.Helper()
	return mustConfigPlan(t, maxFindings,
		[]policy.Component{
			mustConfigComponent(t, "backend", "backend/**"),
			mustConfigComponent(t, "frontend", "frontend/**"),
			mustConfigComponent(t, "shared", "frontend/shared/**"),
		},
		[]policy.Rule{
			mustConfigCapabilityRule(t, "backend-run", "backend",
				[]string{"backend-api"}, []policy.AllowedKind{policy.AllowedKindProject}),
			mustConfigRule(t, "frontend-deps", "frontend",
				[]policy.TargetRef{policy.NewComponentTargetRef(mustComponentName(t, "shared"))},
				[]policy.AllowedKind{policy.AllowedKindProject}),
		},
		nil,
		[]policy.Capability{
			mustConfigCapability(t, "backend-api", "backend", packagePath, functions),
		},
	)
}

func staticCapabilityConfigAdapter(
	requests *[][]domainanalysis.CapabilityRequest,
	records ...domainanalysis.AnalysisRecord,
) *adapterStub {
	return &adapterStub{
		analyze: func(
			ctx context.Context,
			request domainanalysis.AnalysisRequest,
			sink port.AnalysisRecordSink,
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

func TestCheckAcceptsDormantGoCapabilityWithUnsupportedAdapter(t *testing.T) {
	target := repositoryTarget(t)
	plan := mixedCapabilityConfigPlan(t, 10, "example.com/missing/tool", []string{"Missing"})
	var requests [][]domainanalysis.CapabilityRequest
	adapter := staticCapabilityConfigAdapter(&requests,
		configUnitRecord(t, 1, "frontend/app.ts"),
	)
	check := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)

	result, err := check.Check(t.Context(), configcheck.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("State() = %q, want pass (%+v)", result.State(), result.Findings())
	}
	if adapter.calls != 1 {
		t.Fatalf("Analyze called %d times, want 1", adapter.calls)
	}
	if len(requests) != 1 || len(requests[0]) != 0 {
		t.Fatalf("capability requests = %+v, want none", requests)
	}
	if hash, ok := result.PolicyHash(); !ok || hash != plan.Hash() {
		t.Fatalf("PolicyHash() = %q, %v, want compiled hash", hash, ok)
	}
	counts := result.Summary().Counts()
	if counts.Units != 1 || counts.InvalidPolicy != 0 || counts.Incomplete != 0 {
		t.Fatalf("summary counts = %+v, want one valid unit", counts)
	}
	if findings := result.Findings(); len(findings) != 0 {
		t.Fatalf("findings = %+v, want none", findings)
	}
	if _, ok := result.Report(); !ok {
		t.Fatal("dormant capability pass omitted the applicability report")
	}
}

func TestCheckRejectsObservedCapabilityRuleWithUnsupportedAdapter(t *testing.T) {
	cases := []struct {
		name string
		unit string
	}{
		{name: "ordinary source unit", unit: "backend/api.go"},
		{name: "nominal TypeScript unit", unit: "backend/feature.ts"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			target := repositoryTarget(t)
			plan := mixedCapabilityConfigPlan(t, 10, "example.com/mixed/backend", []string{"Run"})
			var requests [][]domainanalysis.CapabilityRequest
			adapter := staticCapabilityConfigAdapter(&requests,
				configUnitRecord(t, 1, testCase.unit),
			)
			check := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)

			result, err := check.Check(t.Context(), configcheck.Request{})
			if err != nil {
				t.Fatalf("Check: %v", err)
			}
			if result.State() != domainanalysis.StateInvalidPolicy {
				t.Fatalf("State() = %q, want invalid-policy", result.State())
			}
			if adapter.calls != 1 {
				t.Fatalf("Analyze called %d times, want 1", adapter.calls)
			}
			if len(requests) != 1 || len(requests[0]) != 0 {
				t.Fatalf("capability requests = %+v, want none", requests)
			}
			findings := result.Findings()
			if len(findings) != 1 ||
				findings[0].Code().String() != "adapter-capability-unavailable" {
				t.Fatalf("findings = %+v, want adapter-capability-unavailable", findings)
			}
			if counts := result.Summary().Counts(); counts.InvalidPolicy != 1 {
				t.Fatalf("summary counts = %+v, want one invalid-policy", counts)
			}
			if hash, ok := result.PolicyHash(); !ok || hash != plan.Hash() {
				t.Fatalf("PolicyHash() = %q, %v, want compiled hash", hash, ok)
			}
		})
	}
}

func TestCheckRejectsLateCapabilityRuleBeyondBoundedReport(t *testing.T) {
	target := repositoryTarget(t)
	plan := mustConfigPlan(t, 1,
		[]policy.Component{
			mustConfigComponent(t, "backend", "backend/**"),
			mustConfigComponent(t, "frontend", "frontend/**"),
			mustConfigComponent(t, "frontend-alias", "frontend/**"),
		},
		[]policy.Rule{
			mustConfigCapabilityRule(t, "backend-run", "backend",
				[]string{"backend-api"}, []policy.AllowedKind{policy.AllowedKindProject}),
			mustConfigRule(t, "frontend-deps", "frontend", nil,
				[]policy.AllowedKind{policy.AllowedKindProject}),
		},
		nil,
		[]policy.Capability{
			mustConfigCapability(t, "backend-api", "backend", "example.com/mixed/backend", []string{"Run"}),
		},
	)
	var requests [][]domainanalysis.CapabilityRequest
	adapter := staticCapabilityConfigAdapter(&requests,
		configUnitRecord(t, 1, "frontend/a.ts"),
		configUnitRecord(t, 2, "frontend/b.ts"),
		configUnitRecord(t, 3, "backend/late.ts"),
	)
	check := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)

	result, err := check.Check(t.Context(), configcheck.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("State() = %q, want invalid-policy", result.State())
	}
	if !result.Summary().Truncated() {
		t.Fatal("Truncated() = false, want bounded overlap report truncation")
	}
	findings := result.Findings()
	if len(findings) != 1 ||
		findings[0].Code().String() != "adapter-capability-unavailable" {
		t.Fatalf("findings = %+v, want adapter-capability-unavailable", findings)
	}
	if len(requests) != 1 || len(requests[0]) != 0 {
		t.Fatalf("capability requests = %+v, want none", requests)
	}
}

func TestCheckDormantCapabilityWithDiagnosticRemainsIncomplete(t *testing.T) {
	target := repositoryTarget(t)
	plan := mixedCapabilityConfigPlan(t, 10, "example.com/mixed/backend", []string{"Run"})
	var requests [][]domainanalysis.CapabilityRequest
	adapter := staticCapabilityConfigAdapter(&requests,
		configUnitRecord(t, 1, "frontend/app.ts"),
		mustDiagnosticRecord(t, 2, "profile-unsupported", "Unsupported configuration.", "tsconfig.json", 1),
	)
	check := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)

	result, err := check.Check(t.Context(), configcheck.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("State() = %q, want incomplete", result.State())
	}
	counts := result.Summary().Counts()
	if counts.Incomplete != 1 || counts.InvalidPolicy != 0 {
		t.Fatalf("summary counts = %+v, want incomplete without invalid-policy", counts)
	}
	if _, ok := result.Report(); ok {
		t.Fatal("diagnostic result exposed a report")
	}
	if len(requests) != 1 || len(requests[0]) != 0 {
		t.Fatalf("capability requests = %+v, want none", requests)
	}
}
