package analysis

import (
	"context"
	"encoding/hex"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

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
