package explain_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
	"testing"
	"time"

	appanalysis "github.com/soulcodex/valado/internal/application/analysis"
	"github.com/soulcodex/valado/internal/application/check"
	"github.com/soulcodex/valado/internal/application/explain"
	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

type targetStub struct {
	target  policy.RepositoryTarget
	failure *port.Failure
	calls   int
}

func (s *targetStub) ResolveRead(
	context.Context,
	port.TargetRequest,
) (policy.RepositoryTarget, *port.Failure) {
	s.calls++
	return s.target, s.failure
}

type manifestStub struct {
	plan    policy.PolicyPlan
	failure *port.Failure
}

func (s manifestStub) Compile(
	context.Context,
	policy.RepositoryTarget,
	time.Time,
) (policy.PolicyPlan, *port.Failure) {
	return s.plan, s.failure
}

type adapterStub struct {
	analyze func(context.Context, domainanalysis.AnalysisRequest, port.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error)
}

func (a *adapterStub) Describe(context.Context) (domainanalysis.AdapterCapabilities, error) {
	identity, err := domainanalysis.NewAdapterIdentity("go", "v1")
	if err != nil {
		return domainanalysis.AdapterCapabilities{}, err
	}
	return domainanalysis.NewAdapterCapabilities(identity, true)
}

func (a *adapterStub) Analyze(
	ctx context.Context,
	request domainanalysis.AnalysisRequest,
	sink port.AnalysisRecordSink,
) (domainanalysis.AnalysisSummary, error) {
	return a.analyze(ctx, request, sink)
}

func mustCode(t *testing.T, value string) domainanalysis.Code {
	t.Helper()
	code, err := domainanalysis.NewCode(value)
	if err != nil {
		t.Fatalf("NewCode(%q): %v", value, err)
	}
	return code
}

func mustLogicalPath(t *testing.T, value string) policy.LogicalPath {
	t.Helper()
	path, err := policy.NewLogicalPath(value)
	if err != nil {
		t.Fatalf("NewLogicalPath(%q): %v", value, err)
	}
	return path
}

func mustPlan(t *testing.T, maxFindings int) policy.PolicyPlan {
	t.Helper()
	selector, err := policy.ParseSelector("internal/**")
	if err != nil {
		t.Fatalf("ParseSelector: %v", err)
	}
	name, err := policy.NewComponentName("app")
	if err != nil {
		t.Fatalf("NewComponentName: %v", err)
	}
	component, err := policy.NewPathComponent(name, []policy.Selector{selector})
	if err != nil {
		t.Fatalf("NewPathComponent: %v", err)
	}
	limits, err := policy.NewLimits(maxFindings)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	plan, err := policy.NewPolicyPlan(policy.PolicyPlanInput{
		Components: []policy.Component{component},
		Limits:     limits,
	})
	if err != nil {
		t.Fatalf("NewPolicyPlan: %v", err)
	}
	return plan
}

func repositoryTarget(t *testing.T) policy.RepositoryTarget {
	t.Helper()
	root := t.TempDir()
	target, err := policy.NewRepositoryTarget(
		root,
		filepath.Join(root, "valado.yaml"),
		"valado.yaml",
	)
	if err != nil {
		t.Fatalf("NewRepositoryTarget: %v", err)
	}
	return target
}

func newCheck(
	t *testing.T,
	targets port.TargetResolver,
	manifests port.ManifestCompiler,
	adapter port.Adapter,
) *check.Check {
	t.Helper()
	checker, err := check.New(check.Dependencies{
		Targets:   targets,
		Manifests: manifests,
		Adapter:   adapter,
	})
	if err != nil {
		t.Fatalf("check.New: %v", err)
	}
	return checker
}

func unitRecord(t *testing.T, sequence domainanalysis.RecordSequence, path string) domainanalysis.AnalysisRecord {
	t.Helper()
	unit, err := domainanalysis.NewUnit(mustLogicalPath(t, path))
	if err != nil {
		t.Fatalf("NewUnit: %v", err)
	}
	record, err := domainanalysis.NewUnitRecord(sequence, unit)
	if err != nil {
		t.Fatalf("NewUnitRecord: %v", err)
	}
	return record
}

func diagnosticRecord(
	t *testing.T,
	sequence domainanalysis.RecordSequence,
	codeValue, messageValue string,
) domainanalysis.AnalysisRecord {
	t.Helper()
	message, err := domainanalysis.NewMessage(messageValue)
	if err != nil {
		t.Fatalf("NewMessage: %v", err)
	}
	diagnostic, err := domainanalysis.NewDiagnostic(mustCode(t, codeValue), message, nil)
	if err != nil {
		t.Fatalf("NewDiagnostic: %v", err)
	}
	record, err := domainanalysis.NewDiagnosticRecord(sequence, diagnostic)
	if err != nil {
		t.Fatalf("NewDiagnosticRecord: %v", err)
	}
	return record
}

func writeVerifiedStream(
	ctx context.Context,
	sink port.AnalysisRecordSink,
	body []domainanalysis.AnalysisRecord,
) (domainanalysis.AnalysisSummary, error) {
	hasher := sha256.New()
	units, edges, diagnostics := 0, 0, 0
	capabilityPackages, capabilityUses := 0, 0
	for _, record := range body {
		frame, err := appanalysis.CanonicalFrame(record)
		if err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		if _, err := hasher.Write(frame); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		switch record.Kind() {
		case domainanalysis.RecordUnit:
			units++
		case domainanalysis.RecordDependencyEdge:
			edges++
		case domainanalysis.RecordCapabilityPackage:
			capabilityPackages++
		case domainanalysis.RecordCapabilityUse:
			capabilityUses++
		case domainanalysis.RecordDiagnostic:
			diagnostics++
		}
		if err := sink.Write(ctx, record); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
	}
	digest, err := domainanalysis.ParseRecordDigest(hex.EncodeToString(hasher.Sum(nil)))
	if err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	counts, err := domainanalysis.NewRecordCounts(units, edges, capabilityPackages, capabilityUses, diagnostics)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	end, err := domainanalysis.NewAnalysisEnd(digest, counts)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	endRecord, err := domainanalysis.NewAnalysisEndRecord(
		domainanalysis.RecordSequence(len(body)),
		end,
	)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	if err := sink.Write(ctx, endRecord); err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	return domainanalysis.NewAnalysisSummary(counts, digest)
}

func staticAdapter(body []domainanalysis.AnalysisRecord) *adapterStub {
	return &adapterStub{
		analyze: func(ctx context.Context, _ domainanalysis.AnalysisRequest, sink port.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error) {
			return writeVerifiedStream(ctx, sink, body)
		},
	}
}

func newExplain(t *testing.T, checker *check.Check) *explain.Explain {
	t.Helper()
	instance, err := explain.New(explain.Dependencies{Check: checker})
	if err != nil {
		t.Fatalf("explain.New: %v", err)
	}
	return instance
}

func TestExplainObservedViolationCarriesTargetedEvidence(t *testing.T) {
	target := repositoryTarget(t)
	plan := mustPlan(t, 10)
	checker := newCheck(t, &targetStub{target: target}, manifestStub{plan: plan},
		staticAdapter([]domainanalysis.AnalysisRecord{
			domainanalysis.NewAnalysisStartRecord(0),
			unitRecord(t, 1, "internal/app"),
		}))
	checkResult, err := checker.Check(t.Context(), port.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	findings := checkResult.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "unclassified-first-party-unit" {
		t.Fatalf("findings = %+v", findings)
	}
	id, ok := findings[0].ID()
	if !ok {
		t.Fatal("finding has no ID")
	}

	result, err := newExplain(t, checker).Explain(t.Context(), explain.Request{FindingID: id.String()})
	if err != nil {
		t.Fatalf("Explain: %v", err)
	}
	if result.State() != domainanalysis.StateViolation {
		t.Fatalf("state = %q", result.State())
	}
	explained := result.Findings()
	if len(explained) != 1 {
		t.Fatalf("findings = %+v, want exactly the target", explained)
	}
	if explained[0].Code().String() != findings[0].Code().String() {
		t.Fatalf("explained code = %q", explained[0].Code())
	}
	explanation, ok := result.Explanation()
	if !ok {
		t.Fatal("explanation is missing")
	}
	unit, ok := explanation.SourceUnit()
	if !ok || unit.String() != "internal/app" {
		t.Fatalf("source unit = %v, %v", unit, ok)
	}
	if components := explanation.SourceComponents(); len(components) != 1 || components[0].String() != "app" {
		t.Fatalf("source components = %v", components)
	}
	if _, ok := explanation.Rule(); ok {
		t.Fatal("unclassified source carried a selected rule")
	}
	if _, ok := explanation.Target(); ok {
		t.Fatal("source-only finding carried target evidence")
	}
	hash, ok := result.PolicyHash()
	if !ok || hash != plan.Hash() {
		t.Fatalf("policy hash = %v, %v", hash, ok)
	}
	if config, ok := result.Config(); !ok || config.String() != "valado.yaml" {
		t.Fatalf("config = %v, %v", config, ok)
	}
}

func TestExplainNoMatchReportsFindingNotObserved(t *testing.T) {
	target := repositoryTarget(t)
	plan := mustPlan(t, 10)
	checker := newCheck(t, &targetStub{target: target}, manifestStub{plan: plan},
		staticAdapter([]domainanalysis.AnalysisRecord{
			domainanalysis.NewAnalysisStartRecord(0),
			unitRecord(t, 1, "internal/app"),
		}))
	result, err := newExplain(t, checker).Explain(t.Context(), explain.Request{
		FindingID: "f1_0000000000000000000000000000000000000000000000000000000000000000",
	})
	if err != nil {
		t.Fatalf("Explain: %v", err)
	}
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("state = %q, want incomplete", result.State())
	}
	if _, ok := result.Explanation(); ok {
		t.Fatal("no-match result synthesized an explanation")
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "finding-not-observed" {
		t.Fatalf("findings = %+v", findings)
	}
	if _, ok := findings[0].ID(); ok {
		t.Fatal("finding-not-observed carried a stable finding ID")
	}
	counts := result.Summary().Counts()
	if counts.Incomplete != 1 || counts.Violations != 1 {
		t.Fatalf("counts = %+v, want the run counts plus one explain-level incomplete", counts)
	}
}

func TestExplainBlockingRunPreservesEvidence(t *testing.T) {
	t.Run("incomplete", func(t *testing.T) {
		target := repositoryTarget(t)
		plan := mustPlan(t, 10)
		checker := newCheck(t, &targetStub{target: target}, manifestStub{plan: plan},
			staticAdapter([]domainanalysis.AnalysisRecord{
				domainanalysis.NewAnalysisStartRecord(0),
				diagnosticRecord(t, 1, "source-parse-failed", "a Go source file could not be parsed"),
			}))
		result, err := newExplain(t, checker).Explain(t.Context(), explain.Request{
			FindingID: "f1_0000000000000000000000000000000000000000000000000000000000000000",
		})
		if err != nil {
			t.Fatalf("Explain: %v", err)
		}
		if result.State() != domainanalysis.StateIncomplete {
			t.Fatalf("state = %q, want incomplete", result.State())
		}
		if _, ok := result.Explanation(); ok {
			t.Fatal("incomplete run released an explanation")
		}
		findings := result.Findings()
		if len(findings) != 1 || findings[0].Code().String() != "source-parse-failed" {
			t.Fatalf("findings = %+v, want blocking diagnostics", findings)
		}
	})

	t.Run("invalid policy", func(t *testing.T) {
		target := repositoryTarget(t)
		failure := port.NewFailure(
			port.FailureInvalidPolicy,
			mustCode(t, "invalid-selector"),
			target.ConfigProvenance(),
			4, 12,
		)
		checker := newCheck(t, &targetStub{target: target}, manifestStub{failure: &failure}, &adapterStub{})
		result, err := newExplain(t, checker).Explain(t.Context(), explain.Request{
			FindingID: "f1_0000000000000000000000000000000000000000000000000000000000000000",
		})
		if err != nil {
			t.Fatalf("Explain: %v", err)
		}
		if result.State() != domainanalysis.StateInvalidPolicy {
			t.Fatalf("state = %q, want invalid-policy", result.State())
		}
		if _, ok := result.Explanation(); ok {
			t.Fatal("invalid policy released an explanation")
		}
		findings := result.Findings()
		if len(findings) != 1 || findings[0].Code().String() != "invalid-selector" {
			t.Fatalf("findings = %+v", findings)
		}
	})
}

func TestExplainParsesIDBeforeTargetResolution(t *testing.T) {
	targets := &targetStub{}
	checker := newCheck(t, targets, manifestStub{}, &adapterStub{})
	result, err := newExplain(t, checker).Explain(t.Context(), explain.Request{
		FindingID: "f1_short",
		Root:      "/Users/example/secret",
	})
	if !errors.Is(err, port.ErrInvalidInvocation) {
		t.Fatalf("error = %v, want invalid invocation", err)
	}
	if result.State() != "" {
		t.Fatalf("result = %+v, want zero result", result)
	}
	if targets.calls != 0 {
		t.Fatalf("target resolver calls = %d, want 0", targets.calls)
	}
}

func TestExplainVerifierFailureIsBlocking(t *testing.T) {
	target := repositoryTarget(t)
	plan := mustPlan(t, 10)
	adapter := &adapterStub{analyze: func(ctx context.Context, _ domainanalysis.AnalysisRequest, sink port.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error) {
		if err := sink.Write(ctx, domainanalysis.NewAnalysisStartRecord(0)); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		return domainanalysis.AnalysisSummary{}, errors.New("adapter stopped")
	}}
	checker := newCheck(t, &targetStub{target: target}, manifestStub{plan: plan}, adapter)
	result, err := newExplain(t, checker).Explain(t.Context(), explain.Request{
		FindingID: "f1_0000000000000000000000000000000000000000000000000000000000000000",
	})
	if err != nil {
		t.Fatalf("Explain: %v", err)
	}
	if result.State() != domainanalysis.StateIncomplete {
		t.Fatalf("state = %q, want incomplete", result.State())
	}
	if _, ok := result.Explanation(); ok {
		t.Fatal("verifier failure released an explanation")
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "analysis-incomplete" {
		t.Fatalf("findings = %+v", findings)
	}
}
