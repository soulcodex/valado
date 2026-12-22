package analysis_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"

	applicationanalysis "github.com/soulcodex/valado/internal/application/analysis"
	applicationanalysisport "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

type adapterFunc func(
	context.Context,
	domainanalysis.AnalysisRequest,
	applicationanalysisport.AnalysisRecordSink,
) (domainanalysis.AnalysisSummary, error)

func (f adapterFunc) Describe(context.Context) (domainanalysis.AdapterCapabilities, error) {
	identity, err := domainanalysis.NewAdapterIdentity("test", "v1")
	if err != nil {
		return domainanalysis.AdapterCapabilities{}, err
	}
	return domainanalysis.NewAdapterCapabilities(identity, true)
}

func (f adapterFunc) Analyze(
	ctx context.Context,
	request domainanalysis.AnalysisRequest,
	sink applicationanalysisport.AnalysisRecordSink,
) (domainanalysis.AnalysisSummary, error) {
	return f(ctx, request, sink)
}

var (
	_ applicationanalysisport.Adapter            = adapterFunc(nil)
	_ applicationanalysisport.AnalysisRecordSink = (*applicationanalysis.Verifier)(nil)
)

func mustLogicalPath(t *testing.T, value string) domainpolicy.LogicalPath {
	t.Helper()
	path, err := domainpolicy.NewLogicalPath(value)
	if err != nil {
		t.Fatalf("NewLogicalPath(%q): %v", value, err)
	}
	return path
}

func mustPolicyHash(t *testing.T) domainpolicy.PolicyHash {
	t.Helper()
	selector, err := domainpolicy.ParseSelector("internal/**")
	if err != nil {
		t.Fatalf("ParseSelector: %v", err)
	}
	name, err := domainpolicy.NewComponentName("application")
	if err != nil {
		t.Fatalf("NewComponentName: %v", err)
	}
	component, err := domainpolicy.NewPathComponent(name, []domainpolicy.Selector{selector})
	if err != nil {
		t.Fatalf("NewPathComponent: %v", err)
	}
	limits, err := domainpolicy.NewLimits(100)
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
	return plan.Hash()
}

func mustRequest(t *testing.T) domainanalysis.AnalysisRequest {
	t.Helper()
	target, err := domainpolicy.NewRepositoryTarget("/work/repo", "/work/repo/valado.yaml", "valado.yaml")
	if err != nil {
		t.Fatalf("NewRepositoryTarget: %v", err)
	}
	request, err := domainanalysis.NewAnalysisRequest(target, mustPolicyHash(t), nil)
	if err != nil {
		t.Fatalf("NewAnalysisRequest: %v", err)
	}
	return request
}

func mustStartRecord(sequence uint64) domainanalysis.AnalysisRecord {
	return domainanalysis.NewAnalysisStartRecord(domainanalysis.RecordSequence(sequence))
}

func mustUnitRecord(t *testing.T, sequence uint64, path string) domainanalysis.AnalysisRecord {
	t.Helper()
	unit, err := domainanalysis.NewUnit(mustLogicalPath(t, path))
	if err != nil {
		t.Fatalf("NewUnit: %v", err)
	}
	record, err := domainanalysis.NewUnitRecord(domainanalysis.RecordSequence(sequence), unit)
	if err != nil {
		t.Fatalf("NewUnitRecord: %v", err)
	}
	return record
}

func mustEndRecord(t *testing.T, sequence uint64, digest string, units, edges, diagnostics int) domainanalysis.AnalysisRecord {
	t.Helper()
	parsed, err := domainanalysis.ParseRecordDigest(digest)
	if err != nil {
		t.Fatalf("ParseRecordDigest: %v", err)
	}
	counts, err := domainanalysis.NewRecordCounts(units, edges, 0, 0, diagnostics)
	if err != nil {
		t.Fatalf("NewRecordCounts: %v", err)
	}
	end, err := domainanalysis.NewAnalysisEnd(parsed, counts)
	if err != nil {
		t.Fatalf("NewAnalysisEnd: %v", err)
	}
	record, err := domainanalysis.NewAnalysisEndRecord(domainanalysis.RecordSequence(sequence), end)
	if err != nil {
		t.Fatalf("NewAnalysisEndRecord: %v", err)
	}
	return record
}

func mustDigest(t *testing.T, records ...domainanalysis.AnalysisRecord) string {
	t.Helper()
	hasher := sha256.New()
	for _, record := range records {
		frame, err := applicationanalysis.CanonicalFrame(record)
		if err != nil {
			t.Fatalf("CanonicalFrame: %v", err)
		}
		if _, err := hasher.Write(frame); err != nil {
			t.Fatalf("hash frame: %v", err)
		}
	}
	return hex.EncodeToString(hasher.Sum(nil))
}

func mustSummary(t *testing.T, digest string, units, edges, diagnostics int) domainanalysis.AnalysisSummary {
	t.Helper()
	parsed, err := domainanalysis.ParseRecordDigest(digest)
	if err != nil {
		t.Fatalf("ParseRecordDigest: %v", err)
	}
	counts, err := domainanalysis.NewRecordCounts(units, edges, 0, 0, diagnostics)
	if err != nil {
		t.Fatalf("NewRecordCounts: %v", err)
	}
	summary, err := domainanalysis.NewAnalysisSummary(counts, parsed)
	if err != nil {
		t.Fatalf("NewAnalysisSummary: %v", err)
	}
	return summary
}

func noopConsumer(context.Context, domainanalysis.AnalysisRecord) error { return nil }

func mustVerifier(t *testing.T, queueLimit int, consumer applicationanalysis.RecordConsumer) *applicationanalysis.Verifier {
	t.Helper()
	verifier, err := applicationanalysis.NewVerifier(applicationanalysis.Options{QueueLimit: queueLimit}, consumer)
	if err != nil {
		t.Fatalf("NewVerifier: %v", err)
	}
	return verifier
}

func requireIncomplete(t *testing.T, err error, reason applicationanalysis.IncompleteReason) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an incomplete outcome, got nil")
	}
	if !errors.Is(err, applicationanalysis.ErrIncomplete) {
		t.Fatalf("error %v is not incomplete", err)
	}
	var incomplete *applicationanalysis.IncompleteError
	if !errors.As(err, &incomplete) {
		t.Fatalf("error %v has no typed incomplete classification", err)
	}
	if incomplete.Reason() != reason {
		t.Fatalf("incomplete reason = %q, want %q (error: %v)", incomplete.Reason(), reason, err)
	}
}

func adapterWriting(t *testing.T, records ...domainanalysis.AnalysisRecord) adapterFunc {
	t.Helper()
	return func(
		ctx context.Context,
		_ domainanalysis.AnalysisRequest,
		sink applicationanalysisport.AnalysisRecordSink,
	) (domainanalysis.AnalysisSummary, error) {
		for _, record := range records {
			if err := sink.Write(ctx, record); err != nil {
				return domainanalysis.AnalysisSummary{}, err
			}
		}
		return domainanalysis.AnalysisSummary{}, nil
	}
}
