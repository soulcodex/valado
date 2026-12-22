package configcheck_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"testing"

	applicationanalysis "github.com/soulcodex/valado/internal/application/analysis"
	applicationanalysisport "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

func writeVerifiedStream(
	ctx context.Context,
	sink applicationanalysisport.AnalysisRecordSink,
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
		default:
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
	endRecord, err := domainanalysis.NewAnalysisEndRecord(domainanalysis.RecordSequence(len(body)), end)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	if err := sink.Write(ctx, endRecord); err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	summary, err := domainanalysis.NewAnalysisSummary(counts, digest)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	return summary, nil
}

func mustDiagnosticRecord(
	t *testing.T,
	sequence domainanalysis.RecordSequence,
	codeValue, messageValue, pathValue string,
	line int,
) domainanalysis.AnalysisRecord {
	t.Helper()
	code := mustCode(t, codeValue)
	message, err := domainanalysis.NewMessage(messageValue)
	if err != nil {
		t.Fatalf("NewMessage(%q): %v", messageValue, err)
	}
	location, err := domainanalysis.NewLocation(mustLogicalPath(t, pathValue), line)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	diagnostic, err := domainanalysis.NewDiagnostic(code, message, &location)
	if err != nil {
		t.Fatalf("NewDiagnostic: %v", err)
	}
	record, err := domainanalysis.NewDiagnosticRecord(sequence, diagnostic)
	if err != nil {
		t.Fatalf("NewDiagnosticRecord: %v", err)
	}
	return record
}
