package analysis_test

import (
	"context"
	"testing"

	applicationanalysis "github.com/soulcodex/valado/internal/application/analysis"
	applicationanalysisport "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

func TestVerifiesKnownAnswerStream(t *testing.T) {
	start := mustStartRecord(0)
	unit := mustUnitRecord(t, 1, "internal/user/domain")
	end := mustEndRecord(t, 2, knownAnswerDigest, 1, 0, 0)

	adapter := func(
		ctx context.Context,
		_ domainanalysis.AnalysisRequest,
		sink applicationanalysisport.AnalysisRecordSink,
	) (domainanalysis.AnalysisSummary, error) {
		for _, record := range []domainanalysis.AnalysisRecord{start, unit, end} {
			if err := sink.Write(ctx, record); err != nil {
				return domainanalysis.AnalysisSummary{}, err
			}
		}
		return mustSummary(t, knownAnswerDigest, 1, 0, 0), nil
	}

	summary, err := mustVerifier(t, 8, noopConsumer).Verify(context.Background(), adapterFunc(adapter), mustRequest(t))
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if summary.Digest().String() != knownAnswerDigest {
		t.Fatalf("summary digest = %s, want %s", summary.Digest(), knownAnswerDigest)
	}
	if counts := summary.Counts(); counts.Units() != 1 || counts.DependencyEdges() != 0 || counts.Diagnostics() != 0 {
		t.Fatalf("summary counts = %+v", counts)
	}
}

func TestVerifiesOrderedEvidenceStream(t *testing.T) {
	start := mustStartRecord(0)
	unit := mustUnitRecord(t, 1, "internal/app")
	edge := mustDependencyEdgeRecord(t, 2, "internal/app", "example.com/legacy")
	diagnostic := mustDiagnosticRecord(t, 3)
	digest := mustDigest(t, start, unit, edge, diagnostic)
	end := mustEndRecord(t, 4, digest, 1, 1, 1)

	adapter := func(
		ctx context.Context,
		_ domainanalysis.AnalysisRequest,
		sink applicationanalysisport.AnalysisRecordSink,
	) (domainanalysis.AnalysisSummary, error) {
		for _, record := range []domainanalysis.AnalysisRecord{start, unit, edge, diagnostic, end} {
			if err := sink.Write(ctx, record); err != nil {
				return domainanalysis.AnalysisSummary{}, err
			}
		}
		return mustSummary(t, digest, 1, 1, 1), nil
	}

	summary, err := mustVerifier(t, 8, noopConsumer).Verify(
		context.Background(),
		adapterFunc(adapter),
		mustRequest(t),
	)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if summary.Digest().String() != digest {
		t.Fatalf("summary digest = %s, want %s", summary.Digest(), digest)
	}
	counts := summary.Counts()
	if counts.Units() != 1 || counts.DependencyEdges() != 1 || counts.Diagnostics() != 1 {
		t.Fatalf("summary counts = units %d, edges %d, diagnostics %d", counts.Units(), counts.DependencyEdges(), counts.Diagnostics())
	}
}

func TestVerifiesCapabilityEvidenceAndRejectsCountMismatch(t *testing.T) {
	start := mustStartRecord(0)
	capabilityPackage := mustCapabilityPackageRecord(t, 1)
	capabilityUse := mustCapabilityUseRecord(t, 2)
	digest := mustDigest(t, start, capabilityPackage, capabilityUse)
	counts, err := domainanalysis.NewRecordCounts(0, 0, 1, 1, 0)
	if err != nil {
		t.Fatalf("NewRecordCounts: %v", err)
	}
	parsed, err := domainanalysis.ParseRecordDigest(digest)
	if err != nil {
		t.Fatalf("ParseRecordDigest: %v", err)
	}
	end, err := domainanalysis.NewAnalysisEnd(parsed, counts)
	if err != nil {
		t.Fatalf("NewAnalysisEnd: %v", err)
	}
	endRecord, err := domainanalysis.NewAnalysisEndRecord(3, end)
	if err != nil {
		t.Fatalf("NewAnalysisEndRecord: %v", err)
	}
	summary, err := domainanalysis.NewAnalysisSummary(counts, parsed)
	if err != nil {
		t.Fatalf("NewAnalysisSummary: %v", err)
	}

	adapter := func(
		ctx context.Context,
		_ domainanalysis.AnalysisRequest,
		sink applicationanalysisport.AnalysisRecordSink,
	) (domainanalysis.AnalysisSummary, error) {
		for _, record := range []domainanalysis.AnalysisRecord{
			start, capabilityPackage, capabilityUse, endRecord,
		} {
			if err := sink.Write(ctx, record); err != nil {
				return domainanalysis.AnalysisSummary{}, err
			}
		}
		return summary, nil
	}
	verified, err := mustVerifier(t, 8, noopConsumer).Verify(
		context.Background(),
		adapterFunc(adapter),
		mustRequest(t),
	)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if verified.Counts().CapabilityPackages() != 1 || verified.Counts().CapabilityUses() != 1 {
		t.Fatalf("verified capability counts = %+v", verified.Counts())
	}

	badCounts, err := domainanalysis.NewRecordCounts(0, 0, 0, 1, 0)
	if err != nil {
		t.Fatalf("NewRecordCounts: %v", err)
	}
	badEnd, err := domainanalysis.NewAnalysisEnd(parsed, badCounts)
	if err != nil {
		t.Fatalf("NewAnalysisEnd: %v", err)
	}
	badEndRecord, err := domainanalysis.NewAnalysisEndRecord(3, badEnd)
	if err != nil {
		t.Fatalf("NewAnalysisEndRecord: %v", err)
	}
	_, err = mustVerifier(t, 8, noopConsumer).Verify(
		context.Background(),
		adapterWriting(t, start, capabilityPackage, capabilityUse, badEndRecord),
		mustRequest(t),
	)
	requireIncomplete(t, err, applicationanalysis.ReasonCountMismatch)
}
