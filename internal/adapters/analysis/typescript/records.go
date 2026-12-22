package typescript

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"sort"
	"strings"

	applicationanalysis "github.com/soulcodex/valado/internal/application/analysis"
	applicationanalysisport "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

type recordWriter struct {
	ctx         context.Context
	sink        applicationanalysisport.AnalysisRecordSink
	hasher      hash.Hash
	sequence    domainanalysis.RecordSequence
	units       int
	edges       int
	diagnostics int
}

func newRecordWriter(ctx context.Context, sink applicationanalysisport.AnalysisRecordSink) *recordWriter {
	return &recordWriter{ctx: ctx, sink: sink, hasher: sha256.New()}
}

func (w *recordWriter) write(record domainanalysis.AnalysisRecord) error {
	if err := w.ctx.Err(); err != nil {
		return err
	}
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
	switch record.Kind() {
	case domainanalysis.RecordUnit:
		w.units++
	case domainanalysis.RecordDependencyEdge:
		w.edges++
	case domainanalysis.RecordDiagnostic:
		w.diagnostics++
	}
	w.sequence++
	return nil
}

func (w *recordWriter) writeStart() error {
	return w.write(domainanalysis.NewAnalysisStartRecord(w.sequence))
}

func (w *recordWriter) writeUnit(path domainpolicy.LogicalPath) error {
	unit, err := domainanalysis.NewUnit(path)
	if err != nil {
		return fmt.Errorf("create unit: %w", err)
	}
	record, err := domainanalysis.NewUnitRecord(w.sequence, unit)
	if err != nil {
		return fmt.Errorf("create unit record: %w", err)
	}
	return w.write(record)
}

func (w *recordWriter) writeDiagnostic(code, message string, location *domainanalysis.Location) error {
	typedCode, err := domainanalysis.NewCode(code)
	if err != nil {
		return fmt.Errorf("create diagnostic code: %w", err)
	}
	typedMessage, err := domainanalysis.NewMessage(message)
	if err != nil {
		return fmt.Errorf("create diagnostic message: %w", err)
	}
	diagnostic, err := domainanalysis.NewDiagnostic(typedCode, typedMessage, location)
	if err != nil {
		return fmt.Errorf("create diagnostic: %w", err)
	}
	record, err := domainanalysis.NewDiagnosticRecord(w.sequence, diagnostic)
	if err != nil {
		return fmt.Errorf("create diagnostic record: %w", err)
	}
	return w.write(record)
}

func (w *recordWriter) finish() (domainanalysis.AnalysisSummary, error) {
	if err := w.ctx.Err(); err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	digest, err := domainanalysis.ParseRecordDigest(hex.EncodeToString(w.hasher.Sum(nil)))
	if err != nil {
		return domainanalysis.AnalysisSummary{}, fmt.Errorf("parse analysis digest: %w", err)
	}
	counts, err := domainanalysis.NewRecordCounts(w.units, w.edges, 0, 0, w.diagnostics)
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
	if err := w.ctx.Err(); err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	summary, err := domainanalysis.NewAnalysisSummary(counts, digest)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, fmt.Errorf("create analysis summary: %w", err)
	}
	return summary, nil
}

func mapStream(
	ctx context.Context,
	root string,
	stream *collectorStream,
	writer *recordWriter,
) (domainanalysis.AnalysisSummary, error) {
	if err := ctx.Err(); err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	if err := validateStream(stream); err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	if err := ctx.Err(); err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	if err := recheck(ctx, root, stream); err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	sources := make(map[string]domainpolicy.LogicalPath, len(stream.sources))
	for _, source := range stream.sources {
		if err := ctx.Err(); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		path, err := domainpolicy.NewLogicalPath(source.Path)
		if err != nil {
			return domainanalysis.AnalysisSummary{}, fmt.Errorf("source path: %w", err)
		}
		sources[source.Path] = path
		if err := writer.writeUnit(path); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
	}
	for _, occurrence := range stream.occurrences {
		if err := ctx.Err(); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		edge, err := occurrenceEdge(occurrence, sources)
		if err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		record, err := domainanalysis.NewDependencyEdgeRecord(writer.sequence, edge)
		if err != nil {
			return domainanalysis.AnalysisSummary{}, fmt.Errorf("create dependency edge record: %w", err)
		}
		if err := writer.write(record); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
	}
	diagnostics := append([]collectorDiagnostic(nil), stream.diagnostics...)
	sort.SliceStable(diagnostics, func(left, right int) bool {
		return diagnosticKey(diagnostics[left]) < diagnosticKey(diagnostics[right])
	})
	for _, diagnostic := range diagnostics {
		location, err := diagnosticLocation(diagnostic)
		if err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		if err := writer.writeDiagnostic(
			diagnostic.Code,
			collectorDiagnosticMessages[diagnostic.Code],
			location,
		); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
	}
	return writer.finish()
}

func occurrenceEdge(
	occurrence collectorOccurrence,
	sources map[string]domainpolicy.LogicalPath,
) (domainanalysis.DependencyEdge, error) {
	source, ok := sources[occurrence.Source]
	if !ok {
		return domainanalysis.DependencyEdge{}, fmt.Errorf("occurrence source %q is not declared", occurrence.Source)
	}
	basis := occurrence.target.standardLibrary
	kind := domainanalysis.DependencyStandardLibrary
	var targetUnit domainpolicy.LogicalPath
	switch {
	case occurrence.target.project != nil:
		basis = occurrence.target.project.Unit
		kind = domainanalysis.DependencyProject
		targetUnit = sources[basis]
	case occurrence.target.external != nil:
		basis = occurrence.target.external.Identity
		kind = domainanalysis.DependencyExternal
	}
	id, err := domainanalysis.NewDependencyID(encodeDependencyID(basis))
	if err != nil {
		return domainanalysis.DependencyEdge{}, fmt.Errorf("dependency identity: %w", err)
	}
	dependency, err := domainanalysis.NewDependency(id, kind)
	if err != nil {
		return domainanalysis.DependencyEdge{}, fmt.Errorf("dependency: %w", err)
	}
	location, err := domainanalysis.NewLocation(source, int(occurrence.Line))
	if err != nil {
		return domainanalysis.DependencyEdge{}, fmt.Errorf("dependency location: %w", err)
	}
	edge, err := domainanalysis.NewDependencyEdge(source, dependency, targetUnit, location)
	if err != nil {
		return domainanalysis.DependencyEdge{}, fmt.Errorf("dependency edge: %w", err)
	}
	return edge, nil
}

func diagnosticLocation(diagnostic collectorDiagnostic) (*domainanalysis.Location, error) {
	if diagnostic.Path == nil || diagnostic.Line == nil {
		return nil, nil
	}
	path, err := domainpolicy.NewLogicalPath(*diagnostic.Path)
	if err != nil {
		return nil, fmt.Errorf("diagnostic location: %w", err)
	}
	location, err := domainanalysis.NewLocation(path, int(*diagnostic.Line))
	if err != nil {
		return nil, fmt.Errorf("diagnostic location: %w", err)
	}
	return &location, nil
}

func diagnosticKey(diagnostic collectorDiagnostic) string {
	path := ""
	if diagnostic.Path != nil {
		path = *diagnostic.Path
	}
	line := uint64(0)
	if diagnostic.Line != nil {
		line = *diagnostic.Line
	}
	column := uint64(0)
	if diagnostic.Column != nil {
		column = *diagnostic.Column
	}
	return fmt.Sprintf("%s\x00%s\x00%020d\x00%020d", diagnostic.Code, path, line, column)
}

func encodeDependencyID(basis string) string {
	var encoded strings.Builder
	encoded.Grow(len(basis))
	for index := 0; index < len(basis); index++ {
		char := basis[index]
		if allowedDependencyByte(char) {
			encoded.WriteByte(char)
			continue
		}
		fmt.Fprintf(&encoded, "%%%02X", char)
	}
	return encoded.String()
}

func allowedDependencyByte(char byte) bool {
	if (char >= 'A' && char <= 'Z') || (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') {
		return true
	}
	return strings.ContainsRune("-._~@/", rune(char))
}
