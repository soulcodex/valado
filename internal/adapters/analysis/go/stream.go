package goadapter

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"

	applicationanalysis "github.com/soulcodex/valado/internal/application/analysis"
	applicationanalysisport "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

type issue struct {
	code     string
	message  string
	location *domainanalysis.Location
}

type streamWriter struct {
	ctx                context.Context
	sink               applicationanalysisport.AnalysisRecordSink
	hasher             hash.Hash
	sequence           domainanalysis.RecordSequence
	units              int
	edges              int
	capabilityPackages int
	capabilityUses     int
	diagnostics        int
}

func newStreamWriter(ctx context.Context, sink applicationanalysisport.AnalysisRecordSink) *streamWriter {
	return &streamWriter{
		ctx:    ctx,
		sink:   sink,
		hasher: sha256.New(),
	}
}

func (w *streamWriter) write(record domainanalysis.AnalysisRecord) error {
	if err := w.sink.Write(w.ctx, record); err != nil {
		return err
	}
	if record.Kind() != domainanalysis.RecordAnalysisEnd {
		frame, err := applicationanalysis.CanonicalFrame(record)
		if err != nil {
			return fmt.Errorf("frame analysis record: %w", err)
		}
		if _, err := w.hasher.Write(frame); err != nil {
			return fmt.Errorf("hash analysis record: %w", err)
		}
	}
	w.sequence++
	switch record.Kind() {
	case domainanalysis.RecordUnit:
		w.units++
	case domainanalysis.RecordDependencyEdge:
		w.edges++
	case domainanalysis.RecordCapabilityPackage:
		w.capabilityPackages++
	case domainanalysis.RecordCapabilityUse:
		w.capabilityUses++
	case domainanalysis.RecordDiagnostic:
		w.diagnostics++
	}
	return nil
}

func (w *streamWriter) writeEvidence(evidence streamEvidence) error {
	for _, unitPath := range evidence.units {
		unit, err := domainanalysis.NewUnit(unitPath)
		if err != nil {
			return fmt.Errorf("create unit evidence: %w", err)
		}
		record, err := domainanalysis.NewUnitRecord(w.sequence, unit)
		if err != nil {
			return fmt.Errorf("create unit record: %w", err)
		}
		if err := w.write(record); err != nil {
			return err
		}
	}
	for _, capabilityPackage := range evidence.capabilityPackages {
		record, err := domainanalysis.NewCapabilityPackageRecord(w.sequence, capabilityPackage)
		if err != nil {
			return fmt.Errorf("create capability package record: %w", err)
		}
		if err := w.write(record); err != nil {
			return err
		}
	}
	for _, capabilityUse := range evidence.capabilityUses {
		record, err := domainanalysis.NewCapabilityUseRecord(w.sequence, capabilityUse)
		if err != nil {
			return fmt.Errorf("create capability use record: %w", err)
		}
		if err := w.write(record); err != nil {
			return err
		}
	}
	for _, edge := range evidence.edges {
		location, err := domainanalysis.NewLocation(edge.location, edge.line)
		if err != nil {
			return fmt.Errorf("create dependency location: %w", err)
		}
		dependencyEdge, err := domainanalysis.NewDependencyEdge(
			edge.sourceUnit,
			edge.dependency,
			edge.targetUnit,
			location,
		)
		if err != nil {
			return fmt.Errorf("create dependency edge: %w", err)
		}
		record, err := domainanalysis.NewDependencyEdgeRecord(w.sequence, dependencyEdge)
		if err != nil {
			return fmt.Errorf("create dependency edge record: %w", err)
		}
		if err := w.write(record); err != nil {
			return err
		}
	}
	for _, entry := range evidence.issues {
		code, err := domainanalysis.NewCode(entry.code)
		if err != nil {
			return fmt.Errorf("create diagnostic code: %w", err)
		}
		message, err := domainanalysis.NewMessage(entry.message)
		if err != nil {
			return fmt.Errorf("create diagnostic message: %w", err)
		}
		diagnostic, err := domainanalysis.NewDiagnostic(code, message, entry.location)
		if err != nil {
			return fmt.Errorf("create diagnostic: %w", err)
		}
		record, err := domainanalysis.NewDiagnosticRecord(w.sequence, diagnostic)
		if err != nil {
			return fmt.Errorf("create diagnostic record: %w", err)
		}
		if err := w.write(record); err != nil {
			return err
		}
	}
	return nil
}

func (w *streamWriter) finish() (domainanalysis.AnalysisSummary, error) {
	digest, err := domainanalysis.ParseRecordDigest(hex.EncodeToString(w.hasher.Sum(nil)))
	if err != nil {
		return domainanalysis.AnalysisSummary{}, fmt.Errorf("parse analysis digest: %w", err)
	}
	counts, err := domainanalysis.NewRecordCounts(
		w.units,
		w.edges,
		w.capabilityPackages,
		w.capabilityUses,
		w.diagnostics,
	)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, fmt.Errorf("create analysis counts: %w", err)
	}
	end, err := domainanalysis.NewAnalysisEnd(digest, counts)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, fmt.Errorf("create analysis end: %w", err)
	}
	record, err := domainanalysis.NewAnalysisEndRecord(w.sequence, end)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, fmt.Errorf("create analysis end record: %w", err)
	}
	if err := w.sink.Write(w.ctx, record); err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	summary, err := domainanalysis.NewAnalysisSummary(counts, digest)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, fmt.Errorf("create analysis summary: %w", err)
	}
	return summary, nil
}
