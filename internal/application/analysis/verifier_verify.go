package analysis

import (
	"context"
	"encoding/hex"
	"errors"

	applicationanalysisport "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

func (v *Verifier) Verify(
	ctx context.Context,
	adapter applicationanalysisport.Adapter,
	request domainanalysis.AnalysisRequest,
) (domainanalysis.AnalysisSummary, error) {
	if err := ctx.Err(); err != nil {
		return domainanalysis.AnalysisSummary{}, newIncomplete(ReasonCancelled, err, "verification cancelled")
	}

	workerCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	consumerErr := make(chan error, 1)
	go func() {
		for record := range v.queue {
			if err := v.consumer(workerCtx, record); err != nil {
				v.mu.Lock()
				if workerCtx.Err() != nil {
					v.recordFailureLocked(ReasonCancelled, workerCtx.Err(), "evidence consumer stopped")
				} else {
					v.recordFailureLocked(ReasonConsumerFailure, err, "evidence consumer rejected a record")
				}
				v.mu.Unlock()
				cancel()
				for range v.queue {
				}
				consumerErr <- err
				return
			}
		}
		consumerErr <- nil
	}()

	summary, analyzeErr := adapter.Analyze(workerCtx, request, v)

	v.mu.Lock()
	v.closed = true
	v.mu.Unlock()
	close(v.queue)
	consumerFailure := <-consumerErr

	v.mu.Lock()
	failure := v.failure
	ended := v.ended
	units, edges, diagnostics := v.units, v.edges, v.diagnostics
	capabilityPackages, capabilityUses := v.capabilityPackages, v.capabilityUses
	digestValue := hex.EncodeToString(v.hasher.Sum(nil))
	v.mu.Unlock()

	counts, err := domainanalysis.NewRecordCounts(
		units, edges, capabilityPackages, capabilityUses, diagnostics,
	)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, newIncomplete(ReasonMalformedRecord, err, "invalid verified counts")
	}
	digest, err := domainanalysis.ParseRecordDigest(digestValue)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, newIncomplete(ReasonMalformedRecord, err, "invalid verified digest")
	}

	if failure != nil {
		return domainanalysis.AnalysisSummary{}, failure
	}
	if consumerFailure != nil {
		return domainanalysis.AnalysisSummary{}, newIncomplete(
			ReasonConsumerFailure,
			consumerFailure,
			"evidence consumer failed",
		)
	}
	if analyzeErr != nil {
		if ctx.Err() != nil || errors.Is(analyzeErr, context.Canceled) || errors.Is(analyzeErr, context.DeadlineExceeded) {
			cause := cancellationIdentity(ctx.Err())
			if cause == nil {
				switch {
				case errors.Is(analyzeErr, context.DeadlineExceeded):
					cause = context.DeadlineExceeded
				case errors.Is(analyzeErr, context.Canceled):
					cause = context.Canceled
				}
			}
			return domainanalysis.AnalysisSummary{}, newIncomplete(ReasonCancelled, cause, "analysis cancelled")
		}
		return domainanalysis.AnalysisSummary{}, newIncomplete(ReasonAdapterFailure, analyzeErr, "adapter analysis failed")
	}
	if err := ctx.Err(); err != nil {
		return domainanalysis.AnalysisSummary{}, newIncomplete(ReasonCancelled, err, "verification cancelled")
	}
	if !ended {
		return domainanalysis.AnalysisSummary{}, newIncomplete(
			ReasonMissingTerminal,
			nil,
			"analysis stream ended without AnalysisEnd",
		)
	}
	if summary.Counts() != counts {
		return domainanalysis.AnalysisSummary{}, newIncomplete(
			ReasonSummaryMismatch,
			nil,
			"adapter summary counts do not match verified evidence",
		)
	}
	if summary.Digest() != digest {
		return domainanalysis.AnalysisSummary{}, newIncomplete(
			ReasonSummaryMismatch,
			nil,
			"adapter summary digest does not match verified evidence",
		)
	}
	verified, err := domainanalysis.NewAnalysisSummary(counts, digest)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, newIncomplete(ReasonMalformedRecord, err, "invalid verified summary")
	}
	return verified, nil
}
