package analysis

import "fmt"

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
