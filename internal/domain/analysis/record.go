package analysis

import (
	"fmt"

	"github.com/soulcodex/valado/internal/domain/policy"
)

type RecordKind string

const (
	RecordAnalysisStart     RecordKind = "AnalysisStart"
	RecordUnit              RecordKind = "Unit"
	RecordDependencyEdge    RecordKind = "DependencyEdge"
	RecordCapabilityPackage RecordKind = "CapabilityPackage"
	RecordCapabilityUse     RecordKind = "CapabilityUse"
	RecordDiagnostic        RecordKind = "Diagnostic"
	RecordAnalysisEnd       RecordKind = "AnalysisEnd"
)

func ParseRecordKind(value string) (RecordKind, error) {
	kind := RecordKind(value)
	switch kind {
	case RecordAnalysisStart, RecordUnit, RecordDependencyEdge, RecordCapabilityPackage,
		RecordCapabilityUse, RecordDiagnostic, RecordAnalysisEnd:
		return kind, nil
	default:
		return "", fmt.Errorf("unsupported record kind %q", value)
	}
}

func (k RecordKind) String() string { return string(k) }

type RecordSequence uint64

func (s RecordSequence) Uint64() uint64 { return uint64(s) }

type RecordDigest struct {
	value string
}

func ParseRecordDigest(value string) (RecordDigest, error) {
	if len(value) != 64 {
		return RecordDigest{}, fmt.Errorf("record digest must contain 64 hexadecimal characters")
	}
	for _, char := range value {
		if (char < '0' || char > '9') && (char < 'a' || char > 'f') {
			return RecordDigest{}, fmt.Errorf("record digest must be lowercase hexadecimal")
		}
	}
	return RecordDigest{value: value}, nil
}

func (d RecordDigest) String() string { return d.value }

func (d RecordDigest) IsZero() bool { return d.value == "" }

type AnalysisStart struct{}

func (AnalysisStart) APIVersion() string { return policy.APIVersion }

type Unit struct {
	logicalPath policy.LogicalPath
}

func NewUnit(logicalPath policy.LogicalPath) (Unit, error) {
	if logicalPath.IsZero() {
		return Unit{}, fmt.Errorf("unit logical path must not be zero")
	}
	return Unit{logicalPath: logicalPath}, nil
}

func (u Unit) LogicalPath() policy.LogicalPath { return u.logicalPath }

func (u Unit) IsZero() bool { return u.logicalPath.IsZero() }

type Location struct {
	path policy.LogicalPath
	line int
}

func NewLocation(path policy.LogicalPath, line int) (Location, error) {
	if path.IsZero() {
		return Location{}, fmt.Errorf("location path must not be zero")
	}
	if path.IsRoot() {
		return Location{}, fmt.Errorf("location path must name a file")
	}
	if line < 1 {
		return Location{}, fmt.Errorf("location line must be positive")
	}
	return Location{path: path, line: line}, nil
}

func (l Location) Path() policy.LogicalPath { return l.path }

func (l Location) Line() int { return l.line }

func (l Location) IsZero() bool { return l.path.IsZero() }

type DependencyEdge struct {
	sourceUnit policy.LogicalPath
	dependency Dependency
	targetUnit policy.LogicalPath
	location   Location
}

func NewDependencyEdge(
	sourceUnit policy.LogicalPath,
	dependency Dependency,
	targetUnit policy.LogicalPath,
	location Location,
) (DependencyEdge, error) {
	if sourceUnit.IsZero() {
		return DependencyEdge{}, fmt.Errorf("dependency edge source unit must not be zero")
	}
	if dependency.IsZero() {
		return DependencyEdge{}, fmt.Errorf("dependency edge dependency must not be zero")
	}
	if location.IsZero() {
		return DependencyEdge{}, fmt.Errorf("dependency edge location must not be zero")
	}
	if dependency.Kind() == DependencyProject && targetUnit.IsZero() {
		return DependencyEdge{}, fmt.Errorf("project dependency edge target unit must not be zero")
	}
	if dependency.Kind() != DependencyProject && !targetUnit.IsZero() {
		return DependencyEdge{}, fmt.Errorf("only project dependency edges may carry a target unit")
	}
	return DependencyEdge{
		sourceUnit: sourceUnit,
		dependency: dependency,
		targetUnit: targetUnit,
		location:   location,
	}, nil
}

func (e DependencyEdge) SourceUnit() policy.LogicalPath { return e.sourceUnit }

func (e DependencyEdge) Dependency() Dependency { return e.dependency }

func (e DependencyEdge) TargetUnit() (policy.LogicalPath, bool) {
	if e.targetUnit.IsZero() {
		return policy.LogicalPath{}, false
	}
	return e.targetUnit, true
}

func (e DependencyEdge) Location() Location { return e.location }

type Diagnostic struct {
	code     Code
	message  Message
	location *Location
}

func NewDiagnostic(code Code, message Message, location *Location) (Diagnostic, error) {
	if code.IsZero() {
		return Diagnostic{}, fmt.Errorf("diagnostic code must not be zero")
	}
	if message.IsZero() {
		return Diagnostic{}, fmt.Errorf("diagnostic message must not be zero")
	}
	diagnostic := Diagnostic{code: code, message: message}
	if location != nil && !location.IsZero() {
		copied := *location
		diagnostic.location = &copied
	}
	return diagnostic, nil
}

func (d Diagnostic) Code() Code { return d.code }

func (d Diagnostic) Message() Message { return d.message }

func (d Diagnostic) Location() (Location, bool) {
	if d.location == nil {
		return Location{}, false
	}
	return *d.location, true
}

type RecordCounts struct {
	units              int
	dependencyEdges    int
	capabilityPackages int
	capabilityUses     int
	diagnostics        int
}

func NewRecordCounts(
	units, dependencyEdges, capabilityPackages, capabilityUses, diagnostics int,
) (RecordCounts, error) {
	if units < 0 || dependencyEdges < 0 || capabilityPackages < 0 ||
		capabilityUses < 0 || diagnostics < 0 {
		return RecordCounts{}, fmt.Errorf("record counts must not be negative")
	}
	return RecordCounts{
		units:              units,
		dependencyEdges:    dependencyEdges,
		capabilityPackages: capabilityPackages,
		capabilityUses:     capabilityUses,
		diagnostics:        diagnostics,
	}, nil
}

func (c RecordCounts) Units() int { return c.units }

func (c RecordCounts) DependencyEdges() int { return c.dependencyEdges }

func (c RecordCounts) CapabilityPackages() int { return c.capabilityPackages }

func (c RecordCounts) CapabilityUses() int { return c.capabilityUses }

func (c RecordCounts) Diagnostics() int { return c.diagnostics }

type AnalysisEnd struct {
	digest RecordDigest
	counts RecordCounts
}

func NewAnalysisEnd(digest RecordDigest, counts RecordCounts) (AnalysisEnd, error) {
	if digest.IsZero() {
		return AnalysisEnd{}, fmt.Errorf("analysis end digest must not be zero")
	}
	return AnalysisEnd{digest: digest, counts: counts}, nil
}

func (e AnalysisEnd) Digest() RecordDigest { return e.digest }

func (e AnalysisEnd) Counts() RecordCounts { return e.counts }

type AnalysisRecord struct {
	sequence          RecordSequence
	kind              RecordKind
	start             *AnalysisStart
	unit              *Unit
	edge              *DependencyEdge
	capabilityPackage *CapabilityPackage
	capabilityUse     *CapabilityUse
	diagnostic        *Diagnostic
	end               *AnalysisEnd
}

func NewAnalysisStartRecord(sequence RecordSequence) AnalysisRecord {
	payload := AnalysisStart{}
	return AnalysisRecord{sequence: sequence, kind: RecordAnalysisStart, start: &payload}
}

func NewUnitRecord(sequence RecordSequence, unit Unit) (AnalysisRecord, error) {
	if unit.IsZero() {
		return AnalysisRecord{}, fmt.Errorf("unit record payload must not be zero")
	}
	return AnalysisRecord{sequence: sequence, kind: RecordUnit, unit: &unit}, nil
}

func NewDependencyEdgeRecord(sequence RecordSequence, edge DependencyEdge) (AnalysisRecord, error) {
	if edge.sourceUnit.IsZero() || edge.dependency.IsZero() || edge.location.IsZero() {
		return AnalysisRecord{}, fmt.Errorf("dependency edge record payload must not be zero")
	}
	return AnalysisRecord{sequence: sequence, kind: RecordDependencyEdge, edge: &edge}, nil
}

func NewDiagnosticRecord(sequence RecordSequence, diagnostic Diagnostic) (AnalysisRecord, error) {
	if diagnostic.code.IsZero() || diagnostic.message.IsZero() {
		return AnalysisRecord{}, fmt.Errorf("diagnostic record payload must not be zero")
	}
	return AnalysisRecord{sequence: sequence, kind: RecordDiagnostic, diagnostic: &diagnostic}, nil
}

func NewCapabilityPackageRecord(sequence RecordSequence, capabilityPackage CapabilityPackage) (AnalysisRecord, error) {
	if capabilityPackage.IsZero() {
		return AnalysisRecord{}, fmt.Errorf("capability package record payload must not be zero")
	}
	return AnalysisRecord{
		sequence:          sequence,
		kind:              RecordCapabilityPackage,
		capabilityPackage: &capabilityPackage,
	}, nil
}

func NewCapabilityUseRecord(sequence RecordSequence, capabilityUse CapabilityUse) (AnalysisRecord, error) {
	if capabilityUse.IsZero() {
		return AnalysisRecord{}, fmt.Errorf("capability use record payload must not be zero")
	}
	return AnalysisRecord{
		sequence:      sequence,
		kind:          RecordCapabilityUse,
		capabilityUse: &capabilityUse,
	}, nil
}

func NewAnalysisEndRecord(sequence RecordSequence, end AnalysisEnd) (AnalysisRecord, error) {
	if end.digest.IsZero() {
		return AnalysisRecord{}, fmt.Errorf("analysis end record payload must not be zero")
	}
	return AnalysisRecord{sequence: sequence, kind: RecordAnalysisEnd, end: &end}, nil
}

func (r AnalysisRecord) Sequence() RecordSequence { return r.sequence }

func (r AnalysisRecord) Kind() RecordKind { return r.kind }

func (r AnalysisRecord) Start() (AnalysisStart, bool) {
	if r.start == nil {
		return AnalysisStart{}, false
	}
	return *r.start, true
}

func (r AnalysisRecord) Unit() (Unit, bool) {
	if r.unit == nil {
		return Unit{}, false
	}
	return *r.unit, true
}

func (r AnalysisRecord) DependencyEdge() (DependencyEdge, bool) {
	if r.edge == nil {
		return DependencyEdge{}, false
	}
	return *r.edge, true
}

func (r AnalysisRecord) CapabilityPackage() (CapabilityPackage, bool) {
	if r.capabilityPackage == nil {
		return CapabilityPackage{}, false
	}
	return *r.capabilityPackage, true
}

func (r AnalysisRecord) CapabilityUse() (CapabilityUse, bool) {
	if r.capabilityUse == nil {
		return CapabilityUse{}, false
	}
	return *r.capabilityUse, true
}

func (r AnalysisRecord) Diagnostic() (Diagnostic, bool) {
	if r.diagnostic == nil {
		return Diagnostic{}, false
	}
	return *r.diagnostic, true
}

func (r AnalysisRecord) End() (AnalysisEnd, bool) {
	if r.end == nil {
		return AnalysisEnd{}, false
	}
	return *r.end, true
}

type AnalysisSummary struct {
	counts RecordCounts
	digest RecordDigest
}

func NewAnalysisSummary(counts RecordCounts, digest RecordDigest) (AnalysisSummary, error) {
	if digest.IsZero() {
		return AnalysisSummary{}, fmt.Errorf("analysis summary digest must not be zero")
	}
	return AnalysisSummary{counts: counts, digest: digest}, nil
}

func (s AnalysisSummary) Counts() RecordCounts { return s.counts }

func (s AnalysisSummary) Digest() RecordDigest { return s.digest }
