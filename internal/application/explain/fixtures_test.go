package explain_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"testing"
	"time"

	applicationanalysis "github.com/soulcodex/valado/internal/application/analysis"
	applicationcheck "github.com/soulcodex/valado/internal/application/check"
	applicationexplain "github.com/soulcodex/valado/internal/application/explain"
	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

type targetStub struct {
	target  domainpolicy.RepositoryTarget
	failure *applicationpolicy.Failure
	calls   int
}

func (s *targetStub) ResolveRead(
	context.Context,
	applicationpolicy.TargetRequest,
) (domainpolicy.RepositoryTarget, *applicationpolicy.Failure) {
	s.calls++
	return s.target, s.failure
}

type manifestStub struct {
	plan    domainpolicy.PolicyPlan
	failure *applicationpolicy.Failure
}

func (s manifestStub) Compile(
	context.Context,
	domainpolicy.RepositoryTarget,
	time.Time,
) (domainpolicy.PolicyPlan, *applicationpolicy.Failure) {
	return s.plan, s.failure
}

type adapterStub struct {
	analyze func(context.Context, domainanalysis.AnalysisRequest, applicationpolicy.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error)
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
	sink applicationpolicy.AnalysisRecordSink,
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

func mustLogicalPath(t *testing.T, value string) domainpolicy.LogicalPath {
	t.Helper()
	path, err := domainpolicy.NewLogicalPath(value)
	if err != nil {
		t.Fatalf("NewLogicalPath(%q): %v", value, err)
	}
	return path
}

func mustPlan(t *testing.T, maxFindings int) domainpolicy.PolicyPlan {
	t.Helper()
	selector, err := domainpolicy.ParseSelector("internal/**")
	if err != nil {
		t.Fatalf("ParseSelector: %v", err)
	}
	name, err := domainpolicy.NewComponentName("app")
	if err != nil {
		t.Fatalf("NewComponentName: %v", err)
	}
	component, err := domainpolicy.NewPathComponent(name, []domainpolicy.Selector{selector})
	if err != nil {
		t.Fatalf("NewPathComponent: %v", err)
	}
	limits, err := domainpolicy.NewLimits(maxFindings)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	plan, err := domainpolicy.NewPolicyPlan(domainpolicy.PolicyPlanInput{
		Components: []domainpolicy.Component{component},
		Limits:     limits,
	})
	if err != nil {
		t.Fatalf("NewPolicyPlan: %v", err)
	}
	return plan
}

func repositoryTarget(t *testing.T) domainpolicy.RepositoryTarget {
	t.Helper()
	root := t.TempDir()
	target, err := domainpolicy.NewRepositoryTarget(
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
	targets applicationpolicy.TargetResolver,
	manifests applicationpolicy.ManifestCompiler,
	adapter applicationpolicy.Adapter,
) *applicationcheck.Check {
	t.Helper()
	checker, err := applicationcheck.New(applicationcheck.Dependencies{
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
	sink applicationpolicy.AnalysisRecordSink,
	body []domainanalysis.AnalysisRecord,
) (domainanalysis.AnalysisSummary, error) {
	hasher := sha256.New()
	units, edges, diagnostics := 0, 0, 0
	capabilityPackages, capabilityUses := 0, 0
	for _, record := range body {
		frame, err := applicationanalysis.CanonicalFrame(record)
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
		analyze: func(ctx context.Context, _ domainanalysis.AnalysisRequest, sink applicationpolicy.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error) {
			return writeVerifiedStream(ctx, sink, body)
		},
	}
}

func newExplain(t *testing.T, checker *applicationcheck.Check) *applicationexplain.Explain {
	t.Helper()
	instance, err := applicationexplain.New(applicationexplain.Dependencies{Check: checker})
	if err != nil {
		t.Fatalf("explain.New: %v", err)
	}
	return instance
}
