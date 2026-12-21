package analysis

import (
	"fmt"

	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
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

func (AnalysisStart) APIVersion() string { return domainpolicy.APIVersion }
