package check_test

import (
	"context"
	"testing"

	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func TestCheckObserveExplainsCapabilityDenial(t *testing.T) {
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
		capabilityUseRecord(
			t, 3,
			"cmd",
			"example.com/app/internal/app",
			"cmd/main.go",
			5,
			"Other",
			domainanalysis.CapabilityObjectFunction,
		),
		edgeRecord(t, 4, "cmd", "example.com/app/internal/app",
			domainanalysis.DependencyProject, "internal/app"),
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))
	result, err := checker.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(result.Findings()) != 1 {
		t.Fatalf("findings = %+v", result.Findings())
	}
	execution, err := checker.Observe(t.Context(), applicationpolicy.Request{}, findingID(t, result.Findings()[0]))
	if err != nil {
		t.Fatalf("Observe: %v", err)
	}
	observation, ok := execution.Observation()
	if !ok {
		t.Fatal("capability finding was not observed")
	}
	decision, ok := observation.Explanation().Decision()
	if !ok || decision.Verdict() != domainanalysis.EdgeDenied {
		t.Fatalf("decision = %+v, %v", decision, ok)
	}
	capability, ok := decision.Capability()
	if !ok || capability.Name().String() != "run-entrypoint" ||
		capability.Target().String() != "app" ||
		capability.Package().String() != "example.com/app/internal/app" {
		t.Fatalf("capability = %+v, %v", capability, ok)
	}
	if functions := capability.Functions(); len(functions) != 1 || functions[0] != "Run" {
		t.Fatalf("capability functions = %v", functions)
	}
}

func TestCheckObserveExplainsContextAndUnclassifiedSource(t *testing.T) {
	t.Run("undeclared context", func(t *testing.T) {
		target := repositoryTarget(t)
		plan := contextPlan(t, 10, []string{"accounts"})
		body := []domainanalysis.AnalysisRecord{
			domainanalysis.NewAnalysisStartRecord(0),
			mustUnitRecord(t, 1, "internal/other/app"),
		}
		checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))
		result, err := checker.Check(t.Context(), applicationpolicy.Request{})
		if err != nil {
			t.Fatalf("Check: %v", err)
		}
		if len(result.Findings()) != 1 {
			t.Fatalf("findings = %+v", result.Findings())
		}
		execution, err := checker.Observe(t.Context(), applicationpolicy.Request{}, findingID(t, result.Findings()[0]))
		if err != nil {
			t.Fatalf("Observe: %v", err)
		}
		observation, ok := execution.Observation()
		if !ok {
			t.Fatal("context finding was not observed")
		}
		explanation := observation.Explanation()
		unit, ok := explanation.SourceUnit()
		if !ok || unit.String() != "internal/other/app" {
			t.Fatalf("source unit = %v, %v", unit, ok)
		}
		if components := explanation.SourceComponents(); len(components) != 1 || components[0].String() != "app" {
			t.Fatalf("source components = %v", components)
		}
		rule, ok := explanation.Rule()
		if !ok || rule.ID().String() != "app-deps" {
			t.Fatalf("rule = %+v, %v", rule, ok)
		}
		context, ok := explanation.Context()
		if !ok || context.Value().String() != "other" || !context.DeclaredMode() || context.Declared() {
			t.Fatalf("context = %+v, %v", context, ok)
		}
	})

	t.Run("unclassified source", func(t *testing.T) {
		target := repositoryTarget(t)
		plan := mustPlan(t, 10,
			[]domainpolicy.Component{mustPathComponent(t, "app", "internal/app/**")},
			nil,
			nil,
		)
		body := []domainanalysis.AnalysisRecord{
			domainanalysis.NewAnalysisStartRecord(0),
			mustUnitRecord(t, 1, "internal/other/service"),
		}
		checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))
		result, err := checker.Check(t.Context(), applicationpolicy.Request{})
		if err != nil {
			t.Fatalf("Check: %v", err)
		}
		if len(result.Findings()) != 1 {
			t.Fatalf("findings = %+v", result.Findings())
		}
		execution, err := checker.Observe(t.Context(), applicationpolicy.Request{}, findingID(t, result.Findings()[0]))
		if err != nil {
			t.Fatalf("Observe: %v", err)
		}
		observation, ok := execution.Observation()
		if !ok {
			t.Fatal("unclassified source was not observed")
		}
		explanation := observation.Explanation()
		if components := explanation.SourceComponents(); len(components) != 0 {
			t.Fatalf("source components = %v, want none", components)
		}
		if _, ok := explanation.Rule(); ok {
			t.Fatal("unclassified source carried a selected rule")
		}
	})
}

func TestCheckObserveSuppressesIncompleteObservationAndContinuesRun(t *testing.T) {
	target := repositoryTarget(t)
	plan := denyPlan(t, 10)
	body := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "internal/app"),
		edgeRecord(t, 2, "internal/app", "example.com/module/internal/domain",
			domainanalysis.DependencyProject, "internal/domain"),
		diagnosticRecord(t, 3, "source-parse-failed", "a Go source file could not be parsed"),
	}
	first := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))
	result, err := first.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	var targetID domainanalysis.FindingID
	for _, finding := range result.Findings() {
		if finding.Code().String() == "dependency-not-allowed" {
			targetID = findingID(t, finding)
		}
	}
	if targetID.IsZero() {
		t.Fatalf("findings = %+v, want a dependency finding", result.Findings())
	}

	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))
	execution, err := checker.Observe(t.Context(), applicationpolicy.Request{}, targetID)
	if err != nil {
		t.Fatalf("Observe: %v", err)
	}
	if _, ok := execution.Observation(); ok {
		t.Fatal("incomplete analysis released a partial observation")
	}
	counts := execution.Result().Summary().Counts()
	if counts.Violations != 1 || counts.Incomplete != 1 || counts.Edges != 1 {
		t.Fatalf("counts = %+v, want the later diagnostic consumed", counts)
	}
}

func TestCheckObserveUsesTheSameAnalysisRequest(t *testing.T) {
	target := repositoryTarget(t)
	plan := mustPlan(t, 10,
		[]domainpolicy.Component{mustPathComponent(t, "app", "internal/app/**")},
		nil,
		[]domainpolicy.Capability{
			mustCapability(t, "run-entrypoint", "app",
				"example.com/app/internal/app", []string{"Run"}),
		},
	)
	requests := make([]domainanalysis.AnalysisRequest, 0, 2)
	adapter := &adapterStub{
		capabilityResolution: true,
		analyze: func(ctx context.Context, request domainanalysis.AnalysisRequest, sink applicationpolicy.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error) {
			requests = append(requests, request)
			return writeVerifiedStream(ctx, sink, []domainanalysis.AnalysisRecord{
				domainanalysis.NewAnalysisStartRecord(0),
				mustUnitRecord(t, 1, "internal/app"),
				capabilityPackageRecord(
					t, 2,
					"example.com/app/internal/app",
					"internal/app",
					mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
				),
			})
		},
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, adapter)

	result, err := checker.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(result.Findings()) != 1 {
		t.Fatalf("findings = %+v", result.Findings())
	}
	if _, err := checker.Observe(t.Context(), applicationpolicy.Request{}, findingID(t, result.Findings()[0])); err != nil {
		t.Fatalf("Observe: %v", err)
	}
	if len(requests) != 2 {
		t.Fatalf("analysis requests = %d, want 2", len(requests))
	}
	first, second := requests[0], requests[1]
	if first.Target() != second.Target() || first.PolicyHash() != second.PolicyHash() {
		t.Fatal("observation changed the analysis target or policy hash")
	}
	firstCapabilities := first.Capabilities()
	secondCapabilities := second.Capabilities()
	if len(firstCapabilities) != 1 || len(secondCapabilities) != 1 {
		t.Fatalf("capabilities = %d and %d, want one in both requests",
			len(firstCapabilities), len(secondCapabilities))
	}
	if firstCapabilities[0].Name() != secondCapabilities[0].Name() ||
		firstCapabilities[0].Package() != secondCapabilities[0].Package() {
		t.Fatal("observation changed the capability analysis request")
	}
}
