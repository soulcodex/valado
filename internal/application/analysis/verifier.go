package analysis

import (
	"context"
	"crypto/sha256"
	"fmt"
	"hash"
	"sync"

	applicationanalysisport "github.com/soulcodex/valado/internal/application/port"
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

var _ applicationanalysisport.AnalysisRecordSink = (*Verifier)(nil)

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
