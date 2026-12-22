package configcheck_test

import (
	"testing"

	applicationconfigcheck "github.com/soulcodex/valado/internal/application/configcheck"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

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
	kind domainanalysis.DependencyKind,
	target string,
	members ...domainanalysis.CapabilityMember,
) domainanalysis.AnalysisRecord {
	t.Helper()
	dependency := mustDependency(t, packagePath, kind)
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

func runCapabilityConfigCheck(
	t *testing.T,
	records ...domainanalysis.AnalysisRecord,
) applicationconfigcheck.Result {
	t.Helper()
	return runConfigCheckWithPlan(t, testPlan(t, 10, true), records...)
}
