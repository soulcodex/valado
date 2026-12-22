package analysis_test

import (
	"context"
	"strings"
	"testing"

	applicationanalysis "github.com/soulcodex/valado/internal/application/analysis"
	applicationanalysisport "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

func TestRejectsMalformedStreams(t *testing.T) {
	start := mustStartRecord(0)
	unit := mustUnitRecord(t, 1, "internal/app")
	startDigest := mustDigest(t, start)
	emptyEnd := mustEndRecord(t, 1, startDigest, 0, 0, 0)
	knownStart := mustStartRecord(0)
	knownUnit := mustUnitRecord(t, 1, "internal/user/domain")
	knownEnd := mustEndRecord(t, 2, knownAnswerDigest, 1, 0, 0)

	tests := []struct {
		name    string
		records []domainanalysis.AnalysisRecord
		reason  applicationanalysis.IncompleteReason
	}{
		{
			name:    "missing start",
			records: []domainanalysis.AnalysisRecord{mustUnitRecord(t, 0, "internal/app")},
			reason:  applicationanalysis.ReasonMissingStart,
		},
		{
			name:    "sequence gap",
			records: []domainanalysis.AnalysisRecord{start, mustUnitRecord(t, 2, "internal/app")},
			reason:  applicationanalysis.ReasonSequence,
		},
		{
			name:    "duplicate sequence",
			records: []domainanalysis.AnalysisRecord{start, mustUnitRecord(t, 0, "internal/app")},
			reason:  applicationanalysis.ReasonSequence,
		},
		{
			name: "unordered sequence",
			records: []domainanalysis.AnalysisRecord{
				start,
				mustUnitRecord(t, 2, "internal/app"),
				mustUnitRecord(t, 1, "internal/other"),
			},
			reason: applicationanalysis.ReasonSequence,
		},
		{
			name:    "duplicate start",
			records: []domainanalysis.AnalysisRecord{start, mustStartRecord(1)},
			reason:  applicationanalysis.ReasonUnexpectedStart,
		},
		{
			name:    "missing terminal",
			records: []domainanalysis.AnalysisRecord{start, unit},
			reason:  applicationanalysis.ReasonMissingTerminal,
		},
		{
			name:    "second terminal",
			records: []domainanalysis.AnalysisRecord{start, emptyEnd, mustEndRecord(t, 2, startDigest, 0, 0, 0)},
			reason:  applicationanalysis.ReasonAfterTerminal,
		},
		{
			name:    "record after terminal",
			records: []domainanalysis.AnalysisRecord{start, emptyEnd, mustUnitRecord(t, 2, "internal/app")},
			reason:  applicationanalysis.ReasonAfterTerminal,
		},
		{
			name:    "count mismatch",
			records: []domainanalysis.AnalysisRecord{knownStart, knownUnit, mustEndRecord(t, 2, knownAnswerDigest, 2, 0, 0)},
			reason:  applicationanalysis.ReasonCountMismatch,
		},
		{
			name:    "digest mismatch",
			records: []domainanalysis.AnalysisRecord{knownStart, knownUnit, mustEndRecord(t, 2, strings.Repeat("0", 64), 1, 0, 0)},
			reason:  applicationanalysis.ReasonDigestMismatch,
		},
		{
			name:    "altered payload",
			records: []domainanalysis.AnalysisRecord{knownStart, mustUnitRecord(t, 1, "internal/user/other"), knownEnd},
			reason:  applicationanalysis.ReasonDigestMismatch,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := mustVerifier(t, 8, noopConsumer).Verify(
				context.Background(),
				adapterWriting(t, test.records...),
				mustRequest(t),
			)
			requireIncomplete(t, err, test.reason)
		})
	}
}

func TestRejectsAdapterSummaryMismatch(t *testing.T) {
	start := mustStartRecord(0)
	unit := mustUnitRecord(t, 1, "internal/app")
	digest := mustDigest(t, start, unit)
	end := mustEndRecord(t, 2, digest, 1, 0, 0)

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
		return mustSummary(t, digest, 2, 0, 0), nil
	}

	_, err := mustVerifier(t, 8, noopConsumer).Verify(context.Background(), adapterFunc(adapter), mustRequest(t))
	requireIncomplete(t, err, applicationanalysis.ReasonSummaryMismatch)
}
