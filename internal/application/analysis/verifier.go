package analysis

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"sync"

	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

type Options struct {
	QueueLimit int
}

type RecordConsumer func(ctx context.Context, record domainanalysis.AnalysisRecord) error

type Verifier struct {
	mu                 sync.Mutex
	queue              chan domainanalysis.AnalysisRecord
	consumer           RecordConsumer
	hasher             hash.Hash
	expected           domainanalysis.RecordSequence
	started            bool
	ended              bool
	closed             bool
	units              int
	edges              int
	capabilityPackages int
	capabilityUses     int
	diagnostics        int
	failure            *IncompleteError
}

var _ port.AnalysisRecordSink = (*Verifier)(nil)

func NewVerifier(options Options, consumer RecordConsumer) (*Verifier, error) {
	if options.QueueLimit <= 0 {
		return nil, fmt.Errorf("analysis evidence queue limit must be positive")
	}
	if consumer == nil {
		return nil, fmt.Errorf("analysis evidence consumer must be set")
	}
	return &Verifier{
		queue:    make(chan domainanalysis.AnalysisRecord, options.QueueLimit),
		consumer: consumer,
		hasher:   sha256.New(),
	}, nil
}

func (v *Verifier) Write(ctx context.Context, record domainanalysis.AnalysisRecord) error {
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.failure != nil {
		return v.failure
	}
	if v.closed {
		return v.failLocked(ReasonClosed, nil, "analysis evidence sink is closed")
	}
	if err := ctx.Err(); err != nil {
		return v.failLocked(ReasonCancelled, err, "write cancelled")
	}
	if record.Sequence() != v.expected {
		return v.failLocked(
			ReasonSequence,
			nil,
			"record sequence %d, want %d",
			record.Sequence().Uint64(),
			v.expected.Uint64(),
		)
	}
	if v.ended {
		return v.failLocked(ReasonAfterTerminal, nil, "record after AnalysisEnd")
	}

	kind := record.Kind()
	if !v.started {
		if kind != domainanalysis.RecordAnalysisStart {
			return v.failLocked(ReasonMissingStart, nil, "first record is %q", kind)
		}
		if _, ok := record.Start(); !ok {
			return v.failLocked(ReasonMalformedRecord, nil, "AnalysisStart payload is missing")
		}
		v.started = true
		return v.acceptLocked(ctx, record)
	}

	switch kind {
	case domainanalysis.RecordAnalysisStart:
		return v.failLocked(ReasonUnexpectedStart, nil, "duplicate AnalysisStart")
	case domainanalysis.RecordUnit:
		if _, ok := record.Unit(); !ok {
			return v.failLocked(ReasonMalformedRecord, nil, "Unit payload is missing")
		}
		v.units++
	case domainanalysis.RecordDependencyEdge:
		if _, ok := record.DependencyEdge(); !ok {
			return v.failLocked(ReasonMalformedRecord, nil, "DependencyEdge payload is missing")
		}
		v.edges++
	case domainanalysis.RecordCapabilityPackage:
		if _, ok := record.CapabilityPackage(); !ok {
			return v.failLocked(ReasonMalformedRecord, nil, "CapabilityPackage payload is missing")
		}
		v.capabilityPackages++
	case domainanalysis.RecordCapabilityUse:
		if _, ok := record.CapabilityUse(); !ok {
			return v.failLocked(ReasonMalformedRecord, nil, "CapabilityUse payload is missing")
		}
		v.capabilityUses++
	case domainanalysis.RecordDiagnostic:
		if _, ok := record.Diagnostic(); !ok {
			return v.failLocked(ReasonMalformedRecord, nil, "Diagnostic payload is missing")
		}
		v.diagnostics++
	case domainanalysis.RecordAnalysisEnd:
		end, ok := record.End()
		if !ok {
			return v.failLocked(ReasonMalformedRecord, nil, "AnalysisEnd payload is missing")
		}
		if declared := end.Digest().String(); declared != hex.EncodeToString(v.hasher.Sum(nil)) {
			return v.failLocked(ReasonDigestMismatch, nil, "declared digest does not match evidence")
		}
		counts := end.Counts()
		if counts.Units() != v.units ||
			counts.DependencyEdges() != v.edges ||
			counts.CapabilityPackages() != v.capabilityPackages ||
			counts.CapabilityUses() != v.capabilityUses ||
			counts.Diagnostics() != v.diagnostics {
			return v.failLocked(ReasonCountMismatch, nil, "declared counts do not match evidence")
		}
		v.ended = true
		v.expected++
		return v.enqueueLocked(ctx, record)
	default:
		return v.failLocked(ReasonMalformedRecord, nil, "unsupported record kind %q", kind)
	}

	return v.acceptLocked(ctx, record)
}

func (v *Verifier) Verify(
	ctx context.Context,
	adapter port.Adapter,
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

func (v *Verifier) acceptLocked(ctx context.Context, record domainanalysis.AnalysisRecord) error {
	frame, err := CanonicalFrame(record)
	if err != nil {
		return v.failLocked(
			ReasonMalformedRecord,
			err,
			"serialize record %d",
			record.Sequence().Uint64(),
		)
	}
	if _, err := v.hasher.Write(frame); err != nil {
		return v.failLocked(
			ReasonHashFailure,
			err,
			"hash record %d",
			record.Sequence().Uint64(),
		)
	}
	v.expected++
	return v.enqueueLocked(ctx, record)
}

func (v *Verifier) enqueueLocked(ctx context.Context, record domainanalysis.AnalysisRecord) error {
	if err := ctx.Err(); err != nil {
		return v.failLocked(ReasonCancelled, err, "write cancelled")
	}
	select {
	case v.queue <- record:
		return nil
	default:
		return v.failLocked(ReasonBackPressure, nil, "analysis evidence queue is full")
	}
}

func (v *Verifier) failLocked(reason IncompleteReason, cause error, format string, args ...any) error {
	v.recordFailureLocked(reason, cause, format, args...)
	return v.failure
}

func (v *Verifier) recordFailureLocked(reason IncompleteReason, cause error, format string, args ...any) {
	if v.failure == nil {
		v.failure = newIncomplete(reason, cause, format, args...)
	}
}
