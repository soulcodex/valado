package analysis

import (
	"encoding/binary"
	"encoding/json"
	"fmt"

	"github.com/gowebpki/jcs"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

type analysisStartPayload struct {
	APIVersion string `json:"apiVersion"`
}

type unitPayload struct {
	LogicalPath string `json:"logicalPath"`
}

type locationPayload struct {
	Path string `json:"path"`
	Line int    `json:"line"`
}

type dependencyPayload struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
}

type dependencyEdgePayload struct {
	SourceUnit string            `json:"sourceUnit"`
	Dependency dependencyPayload `json:"dependency"`
	TargetUnit string            `json:"targetUnit,omitempty"`
	Location   locationPayload   `json:"location"`
}

type diagnosticPayload struct {
	Code     string           `json:"code"`
	Message  string           `json:"message"`
	Location *locationPayload `json:"location,omitempty"`
}

type capabilityMemberPayload struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
}

type capabilityPackagePayload struct {
	Package    string                    `json:"package"`
	Dependency dependencyPayload         `json:"dependency"`
	TargetUnit string                    `json:"targetUnit,omitempty"`
	Members    []capabilityMemberPayload `json:"members"`
}

type capabilityObjectPayload struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
}

type capabilityUsePayload struct {
	SourceUnit string                  `json:"sourceUnit"`
	Package    string                  `json:"package"`
	Location   locationPayload         `json:"location"`
	Object     capabilityObjectPayload `json:"object"`
}

type recordEnvelope struct {
	Sequence uint64 `json:"sequence"`
	Kind     string `json:"kind"`
	Payload  any    `json:"payload"`
}

// CanonicalFrame serializes a non-terminal analysis record as its RFC 8785
// canonical JSON envelope prefixed with its unsigned 64-bit big-endian length.
func CanonicalFrame(record domainanalysis.AnalysisRecord) ([]byte, error) {
	payload, err := payloadFor(record)
	if err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(recordEnvelope{
		Sequence: record.Sequence().Uint64(),
		Kind:     record.Kind().String(),
		Payload:  payload,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal record envelope: %w", err)
	}
	canonical, err := jcs.Transform(encoded)
	if err != nil {
		return nil, fmt.Errorf("canonicalize record envelope: %w", err)
	}
	frame := make([]byte, 8+len(canonical))
	binary.BigEndian.PutUint64(frame[:8], uint64(len(canonical)))
	copy(frame[8:], canonical)
	return frame, nil
}

func payloadFor(record domainanalysis.AnalysisRecord) (any, error) {
	switch record.Kind() {
	case domainanalysis.RecordAnalysisStart:
		start, ok := record.Start()
		if !ok {
			return nil, fmt.Errorf("AnalysisStart payload is missing")
		}
		return analysisStartPayload{APIVersion: start.APIVersion()}, nil
	case domainanalysis.RecordUnit:
		unit, ok := record.Unit()
		if !ok {
			return nil, fmt.Errorf("unit payload is missing")
		}
		return unitPayload{LogicalPath: unit.LogicalPath().String()}, nil
	case domainanalysis.RecordDependencyEdge:
		edge, ok := record.DependencyEdge()
		if !ok {
			return nil, fmt.Errorf("DependencyEdge payload is missing")
		}
		location := edge.Location()
		payload := dependencyEdgePayload{
			SourceUnit: edge.SourceUnit().String(),
			Dependency: dependencyPayload{
				ID:   edge.Dependency().ID().String(),
				Kind: edge.Dependency().Kind().String(),
			},
			Location: locationPayload{
				Path: location.Path().String(),
				Line: location.Line(),
			},
		}
		if targetUnit, ok := edge.TargetUnit(); ok {
			payload.TargetUnit = targetUnit.String()
		}
		return payload, nil
	case domainanalysis.RecordCapabilityPackage:
		capabilityPackage, ok := record.CapabilityPackage()
		if !ok {
			return nil, fmt.Errorf("capability package payload is missing")
		}
		members := make([]capabilityMemberPayload, 0, len(capabilityPackage.Members()))
		for _, member := range capabilityPackage.Members() {
			members = append(members, capabilityMemberPayload{
				Name: member.Name(),
				Kind: member.Kind().String(),
			})
		}
		payload := capabilityPackagePayload{
			Package: capabilityPackage.Package().String(),
			Dependency: dependencyPayload{
				ID:   capabilityPackage.Dependency().ID().String(),
				Kind: capabilityPackage.Dependency().Kind().String(),
			},
			Members: members,
		}
		if targetUnit, ok := capabilityPackage.TargetUnit(); ok {
			payload.TargetUnit = targetUnit.String()
		}
		return payload, nil
	case domainanalysis.RecordCapabilityUse:
		capabilityUse, ok := record.CapabilityUse()
		if !ok {
			return nil, fmt.Errorf("capability use payload is missing")
		}
		return capabilityUsePayload{
			SourceUnit: capabilityUse.SourceUnit().String(),
			Package:    capabilityUse.Package().String(),
			Location: locationPayload{
				Path: capabilityUse.Location().Path().String(),
				Line: capabilityUse.Location().Line(),
			},
			Object: capabilityObjectPayload{
				Name: capabilityUse.Name(),
				Kind: capabilityUse.Kind().String(),
			},
		}, nil
	case domainanalysis.RecordDiagnostic:
		diagnostic, ok := record.Diagnostic()
		if !ok {
			return nil, fmt.Errorf("diagnostic payload is missing")
		}
		payload := diagnosticPayload{
			Code:    diagnostic.Code().String(),
			Message: diagnostic.Message().String(),
		}
		if location, ok := diagnostic.Location(); ok {
			payload.Location = &locationPayload{
				Path: location.Path().String(),
				Line: location.Line(),
			}
		}
		return payload, nil
	default:
		return nil, fmt.Errorf("record kind %q is terminal or unsupported", record.Kind())
	}
}
