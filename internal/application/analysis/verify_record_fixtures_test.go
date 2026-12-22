package analysis_test

import (
	"testing"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func mustCapabilityPackageRecord(t *testing.T, sequence uint64) domainanalysis.AnalysisRecord {
	t.Helper()
	dependencyID, err := domainanalysis.NewDependencyID("example.com/app/internal/app")
	if err != nil {
		t.Fatalf("NewDependencyID: %v", err)
	}
	dependency, err := domainanalysis.NewDependency(dependencyID, domainanalysis.DependencyProject)
	if err != nil {
		t.Fatalf("NewDependency: %v", err)
	}
	packagePath, err := domainpolicy.NewDependencyRef("example.com/app/internal/app")
	if err != nil {
		t.Fatalf("NewDependencyRef: %v", err)
	}
	member, err := domainanalysis.NewCapabilityMember("Run", domainanalysis.CapabilityObjectFunction)
	if err != nil {
		t.Fatalf("NewCapabilityMember: %v", err)
	}
	capabilityPackage, err := domainanalysis.NewCapabilityPackage(
		packagePath,
		dependency,
		mustLogicalPath(t, "internal/app"),
		[]domainanalysis.CapabilityMember{member},
	)
	if err != nil {
		t.Fatalf("NewCapabilityPackage: %v", err)
	}
	record, err := domainanalysis.NewCapabilityPackageRecord(domainanalysis.RecordSequence(sequence), capabilityPackage)
	if err != nil {
		t.Fatalf("NewCapabilityPackageRecord: %v", err)
	}
	return record
}

func mustCapabilityUseRecord(t *testing.T, sequence uint64) domainanalysis.AnalysisRecord {
	t.Helper()
	packagePath, err := domainpolicy.NewDependencyRef("example.com/app/internal/app")
	if err != nil {
		t.Fatalf("NewDependencyRef: %v", err)
	}
	location, err := domainanalysis.NewLocation(mustLogicalPath(t, "internal/app/app.go"), 5)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	capabilityUse, err := domainanalysis.NewCapabilityUse(
		mustLogicalPath(t, "internal/app"),
		packagePath,
		location,
		"Run",
		domainanalysis.CapabilityObjectFunction,
	)
	if err != nil {
		t.Fatalf("NewCapabilityUse: %v", err)
	}
	record, err := domainanalysis.NewCapabilityUseRecord(domainanalysis.RecordSequence(sequence), capabilityUse)
	if err != nil {
		t.Fatalf("NewCapabilityUseRecord: %v", err)
	}
	return record
}

func mustDependencyEdgeRecord(t *testing.T, sequence uint64, source, dependencyID string) domainanalysis.AnalysisRecord {
	t.Helper()
	id, err := domainanalysis.NewDependencyID(dependencyID)
	if err != nil {
		t.Fatalf("NewDependencyID: %v", err)
	}
	dependency, err := domainanalysis.NewDependency(id, domainanalysis.DependencyProject)
	if err != nil {
		t.Fatalf("NewDependency: %v", err)
	}
	location, err := domainanalysis.NewLocation(mustLogicalPath(t, "internal/app/service.go"), 12)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	edge, err := domainanalysis.NewDependencyEdge(
		mustLogicalPath(t, source),
		dependency,
		mustLogicalPath(t, "internal/app"),
		location,
	)
	if err != nil {
		t.Fatalf("NewDependencyEdge: %v", err)
	}
	record, err := domainanalysis.NewDependencyEdgeRecord(domainanalysis.RecordSequence(sequence), edge)
	if err != nil {
		t.Fatalf("NewDependencyEdgeRecord: %v", err)
	}
	return record
}

func mustDiagnosticRecord(t *testing.T, sequence uint64) domainanalysis.AnalysisRecord {
	t.Helper()
	code, err := domainanalysis.NewCode("source-unreadable")
	if err != nil {
		t.Fatalf("NewCode: %v", err)
	}
	message, err := domainanalysis.NewMessage("source could not be read")
	if err != nil {
		t.Fatalf("NewMessage: %v", err)
	}
	diagnostic, err := domainanalysis.NewDiagnostic(code, message, nil)
	if err != nil {
		t.Fatalf("NewDiagnostic: %v", err)
	}
	record, err := domainanalysis.NewDiagnosticRecord(domainanalysis.RecordSequence(sequence), diagnostic)
	if err != nil {
		t.Fatalf("NewDiagnosticRecord: %v", err)
	}
	return record
}
