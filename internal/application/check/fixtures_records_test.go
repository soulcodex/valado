package check_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"testing"

	applicationanalysis "github.com/soulcodex/valado/internal/application/analysis"
	applicationcheck "github.com/soulcodex/valado/internal/application/check"
	applicationanalysisport "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func mustUnitRecord(t *testing.T, sequence domainanalysis.RecordSequence, path string) domainanalysis.AnalysisRecord {
	t.Helper()
	unit, err := domainanalysis.NewUnit(mustLogicalPath(t, path))
	if err != nil {
		t.Fatalf("NewUnit: %v", err)
	}
	record, err := domainanalysis.NewUnitRecord(sequence, unit)
	if err != nil {
		t.Fatalf("NewUnitRecord: %v", err)
	}
	return record
}

func mustDependency(t *testing.T, idValue string, kind domainanalysis.DependencyKind) domainanalysis.Dependency {
	t.Helper()
	id, err := domainanalysis.NewDependencyID(idValue)
	if err != nil {
		t.Fatalf("NewDependencyID(%q): %v", idValue, err)
	}
	dependency, err := domainanalysis.NewDependency(id, kind)
	if err != nil {
		t.Fatalf("NewDependency: %v", err)
	}
	return dependency
}

func edgeRecord(
	t *testing.T,
	sequence domainanalysis.RecordSequence,
	source, dependencyID string,
	kind domainanalysis.DependencyKind,
	target string,
) domainanalysis.AnalysisRecord {
	t.Helper()
	dependency := mustDependency(t, dependencyID, kind)
	targetUnit := domainpolicy.LogicalPath{}
	if target != "" {
		targetUnit = mustLogicalPath(t, target)
	}
	location, err := domainanalysis.NewLocation(mustLogicalPath(t, "internal/app/service.go"), 7)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	edge, err := domainanalysis.NewDependencyEdge(
		mustLogicalPath(t, source),
		dependency,
		targetUnit,
		location,
	)
	if err != nil {
		t.Fatalf("NewDependencyEdge: %v", err)
	}
	record, err := domainanalysis.NewDependencyEdgeRecord(sequence, edge)
	if err != nil {
		t.Fatalf("NewDependencyEdgeRecord: %v", err)
	}
	return record
}

func mustCapabilityMember(
	t *testing.T,
	name string,
	kind domainanalysis.CapabilityObjectKind,
) domainanalysis.CapabilityMember {
	t.Helper()
	member, err := domainanalysis.NewCapabilityMember(name, kind)
	if err != nil {
		t.Fatalf("NewCapabilityMember(%q): %v", name, err)
	}
	return member
}

func capabilityPackageRecord(
	t *testing.T,
	sequence domainanalysis.RecordSequence,
	packagePath string,
	target string,
	members ...domainanalysis.CapabilityMember,
) domainanalysis.AnalysisRecord {
	t.Helper()
	dependency := mustDependency(t, packagePath, domainanalysis.DependencyProject)
	parsed, err := domainpolicy.NewDependencyRef(packagePath)
	if err != nil {
		t.Fatalf("NewDependencyRef(%q): %v", packagePath, err)
	}
	targetUnit := domainpolicy.LogicalPath{}
	if target != "" {
		targetUnit = mustLogicalPath(t, target)
	}
	capabilityPackage, err := domainanalysis.NewCapabilityPackage(parsed, dependency, targetUnit, members)
	if err != nil {
		t.Fatalf("NewCapabilityPackage: %v", err)
	}
	record, err := domainanalysis.NewCapabilityPackageRecord(sequence, capabilityPackage)
	if err != nil {
		t.Fatalf("NewCapabilityPackageRecord: %v", err)
	}
	return record
}

func capabilityExternalPackageRecord(
	t *testing.T,
	sequence domainanalysis.RecordSequence,
	packagePath string,
	members ...domainanalysis.CapabilityMember,
) domainanalysis.AnalysisRecord {
	t.Helper()
	dependency := mustDependency(t, packagePath, domainanalysis.DependencyExternal)
	parsed, err := domainpolicy.NewDependencyRef(packagePath)
	if err != nil {
		t.Fatalf("NewDependencyRef(%q): %v", packagePath, err)
	}
	capabilityPackage, err := domainanalysis.NewCapabilityPackage(parsed, dependency, domainpolicy.LogicalPath{}, members)
	if err != nil {
		t.Fatalf("NewCapabilityPackage: %v", err)
	}
	record, err := domainanalysis.NewCapabilityPackageRecord(sequence, capabilityPackage)
	if err != nil {
		t.Fatalf("NewCapabilityPackageRecord: %v", err)
	}
	return record
}

func capabilityUseRecord(
	t *testing.T,
	sequence domainanalysis.RecordSequence,
	source, packagePath, location string,
	line int,
	name string,
	kind domainanalysis.CapabilityObjectKind,
) domainanalysis.AnalysisRecord {
	t.Helper()
	dependency, err := domainpolicy.NewDependencyRef(packagePath)
	if err != nil {
		t.Fatalf("NewDependencyRef(%q): %v", packagePath, err)
	}
	useLocation, err := domainanalysis.NewLocation(mustLogicalPath(t, location), line)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	capabilityUse, err := domainanalysis.NewCapabilityUse(
		mustLogicalPath(t, source),
		dependency,
		useLocation,
		name,
		kind,
	)
	if err != nil {
		t.Fatalf("NewCapabilityUse: %v", err)
	}
	record, err := domainanalysis.NewCapabilityUseRecord(sequence, capabilityUse)
	if err != nil {
		t.Fatalf("NewCapabilityUseRecord: %v", err)
	}
	return record
}

func diagnosticRecord(
	t *testing.T,
	sequence domainanalysis.RecordSequence,
	codeValue, messageValue string,
) domainanalysis.AnalysisRecord {
	t.Helper()
	message, err := domainanalysis.NewMessage(messageValue)
	if err != nil {
		t.Fatalf("NewMessage(%q): %v", messageValue, err)
	}
	diagnostic, err := domainanalysis.NewDiagnostic(mustCode(t, codeValue), message, nil)
	if err != nil {
		t.Fatalf("NewDiagnostic: %v", err)
	}
	record, err := domainanalysis.NewDiagnosticRecord(sequence, diagnostic)
	if err != nil {
		t.Fatalf("NewDiagnosticRecord: %v", err)
	}
	return record
}

func writeVerifiedStream(
	ctx context.Context,
	sink applicationanalysisport.AnalysisRecordSink,
	body []domainanalysis.AnalysisRecord,
) (domainanalysis.AnalysisSummary, error) {
	hasher := sha256.New()
	units, edges, diagnostics := 0, 0, 0
	capabilityPackages, capabilityUses := 0, 0
	for _, record := range body {
		frame, err := applicationanalysis.CanonicalFrame(record)
		if err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		if _, err := hasher.Write(frame); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		switch record.Kind() {
		case domainanalysis.RecordUnit:
			units++
		case domainanalysis.RecordDependencyEdge:
			edges++
		case domainanalysis.RecordCapabilityPackage:
			capabilityPackages++
		case domainanalysis.RecordCapabilityUse:
			capabilityUses++
		case domainanalysis.RecordDiagnostic:
			diagnostics++
		default:
		}
		if err := sink.Write(ctx, record); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
	}
	digest, err := domainanalysis.ParseRecordDigest(hex.EncodeToString(hasher.Sum(nil)))
	if err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	counts, err := domainanalysis.NewRecordCounts(units, edges, capabilityPackages, capabilityUses, diagnostics)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	end, err := domainanalysis.NewAnalysisEnd(digest, counts)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	endRecord, err := domainanalysis.NewAnalysisEndRecord(domainanalysis.RecordSequence(len(body)), end)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	if err := sink.Write(ctx, endRecord); err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	return domainanalysis.NewAnalysisSummary(counts, digest)
}

func staticAdapter(body []domainanalysis.AnalysisRecord) *adapterStub {
	return &adapterStub{
		capabilityResolution: true,
		analyze: func(ctx context.Context, _ domainanalysis.AnalysisRequest, sink applicationanalysisport.AnalysisRecordSink) (domainanalysis.AnalysisSummary, error) {
			return writeVerifiedStream(ctx, sink, body)
		},
	}
}

func findingID(t *testing.T, finding applicationcheck.Finding) domainanalysis.FindingID {
	t.Helper()
	id, ok := finding.ID()
	if !ok {
		t.Fatal("finding has no ID")
	}
	return id
}
